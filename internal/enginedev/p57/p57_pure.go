package p57

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p56"
	"math"
	"unsafe"
)

func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aD, b, aE, aF, A, d, k, aG, l, r, aH, B, C, D, aI, E int32
	var aJ, aK, aL, F, n, aM, o, s, aN, G, H, I, aO, J, f, aP int32
	var aQ, aR, aS, aT, K, aU, L, aV, aW, aX, aY, aZ, t, N, h, O int32
	var u, a0, a1, a2, P, a3, a4, a5, a6, a7, Q, R, a8, a9, S, T int32
	var ba, bb, bc, bd, v, be, U, p, bf, bg, w, bh, bi, bj, bk, bl int32
	var bm, bn int32
	var c, bo, bp, bq, br, bs, x, bt, bu, bv, bw, V, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, W, bI, q, bJ, bK, X, g, Y, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, Z, bW, bX, aa, bY, bZ int64
	var b0, b1, b2, i, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, ab, ac, cj, ad, ck, cl, cm, ae, af, y, ag, cn int64
	var co, cp, cq, cr, cs, ah, ai, ct, cu, cv, cw, cx, cy, cz, cA, aj int64
	var ak, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, al, am, an, dd, de, df, dg, dh, ao int64
	var di, ap, aq, dj, dk, dl, dm, dn, do, ar int64
	var dp, as, at, au, dq, av, dr, ds, e, aw, dt, ax, z, ay, az, aA float64
	var aB, j, aC, du float64
	aD = m.G0
	b = aD - 5376
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+1136)) < 131073 {
		goto g
	}
	Fn1427(m, b+1136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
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
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(l3)))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bo == 7 {
		goto v
	}
	k = A
w:
	if k == 0 {
		l = A
		goto x
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aG
x:
	if l == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[2])))
	if int32(uint32(r)>>16) != l {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	B = d + aH
	C = r & 65535
	D = C << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	E = B + D + r&65528 + 8
	x = bp
y:
	as = *(*float64)(unsafe.Add(a, uint32(E)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	if base.I32_wrap_i64(x) != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto c
	}
z:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bw
	Fn2483(m, b+944, b+848, b+832)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(V+-1) {
		goto A
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+944))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto i
	}
c:
	dg = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	Fn3806(m, b+3328, b+64, 84560, 1435976)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = du
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	di = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	Fn3806(m, b+1088, b+48, 84576, 1436048)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	aq = 4686018776901091328
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	Fn2464(m, b+3328, b+32, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
j:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bn == 0 {
		goto B
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = do
C:
	m.G0 = b + 5376
	return
a:
	return
v:
	k = base.I32_trunc_sat_f64_u(dp)
	goto w
h:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = br
	Fn1554(m, b+3328, b+864, 149336, 1435328)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	E = b + 3328
	x = bs
	goto y
i:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	Fn2498(m, b+3328, b+800, b+784)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l3)))
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bD == 7 {
		goto D
	}
	n = F
E:
	if n == 0 {
		o = F
		goto F
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aM
F:
	if o == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[5])))
	if int32(uint32(s)>>16) != o {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	G = d + aN
	H = s & 65535
	I = H << 3
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	J = G + I + s&65528 + 8
	W = bE
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	av = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = av
	dr = *(*float64)(unsafe.Add(a, uint32(J)))
	f = d + l1
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))))
	ds = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = dr
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = q
	if 33030144 <= uint32(b+3328) {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+3328)) < 131073 {
		goto l
	}
	Fn1427(m, b+3328)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bK
	Fn3806(m, b+3312, b+752, 146088, 1307456)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	K = Fn3674(m, aS, 6)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	L = K + aU
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 220
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(K)
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = X
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = g
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bV
	Fn529(m, b+3232, b+736, l1, b+720, b+704, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
	e = float64(0)
m:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	aw = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aw
	if Z != 72 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aw))))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aW)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = e
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aa
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if bY != aa {
		goto J
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_lt(e, dt) != 0 {
		goto n
	}
K:
	aC = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aC
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(w)
	if w == 72 {
		goto L
	}
	if w == 0 {
		goto M
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dc
	Fn1559(m, b+3328, b+496, 352, b+480, 1435904, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto j
A:
	if V == 0 {
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = by
	aK = Fn3680(m, b+816)
	a = m.M
	if aK == 0 {
		goto c
	}
	goto i
D:
	n = base.I32_trunc_sat_f64_u(dq)
	goto E
k:
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	Fn1554(m, b+3328, b+768, 172672, 1435400)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	J = b + 3328
	W = bH
	goto G
H:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	Fn2465(m, b+1072, b+592)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto I
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	ax = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = base.I64_extend_i32_u(t)
	if t != 72 {
		goto N
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto o
	}
	h = base.I32_trunc_sat_f64_u(e)
O:
	if 2147483646 < uint32(h) {
		goto p
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto p
	}
	O = base.I32_trunc_sat_f64_u(ax)
	u = d + O
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a0) <= uint32(h) {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a1) <= uint32(h) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a2+h<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = i
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cj
	if base.I32_wrap_i64(ac) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(O)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ck = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ck
	Fn2157(m, b+992, b+368, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
Q:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cm
f:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	Fn3806(m, b+3328, b+352, 149368, 1435616)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	y = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	if y != 1 {
		goto R
	}
	if ag != 1 {
		goto b
	}
	if base.F64_ne(z, ay) != 0 {
		goto b
	}
q:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	Fn3806(m, b+1040, b+304, 149392, 1435688)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	az = *(*float64)(unsafe.Add(a, uint32(l4)))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if ai != 1 {
		goto S
	}
	if ah != 1 {
		goto b
	}
	if base.F64_ne(aA, az) != 0 {
		goto b
	}
r:
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cA
	Fn3806(m, b+3328, b+256, 149504, 1435760)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aj
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	Fn3806(m, b+976, b+240, 149408, 1435832)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cF
	Fn2464(m, b+3328, b+224, b+208, b+192)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cK
	e = base.F64_add(e, float64(1))
	goto m
J:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b2
	aY = Fn3800(m, b+576, b+560)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != -1 {
		goto K
	}
	goto n
d:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ab
	goto e
N:
	if t&127 != 67 {
		goto T
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ca
	Fn1679(m, b+3328, b+432, b+416)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
	goto f
o:
	if base.F64_gt(e, float64(0)) != 0 {
		goto U
	}
	N = 0
V:
	h = N
	goto O
U:
	N = -1
	goto V
p:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b6
	Fn2471(m, b+1008, b+400, b+384)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
P:
	if i&4398046511104 != 0 {
		P = b + 3328
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
T:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cg
	Fn2471(m, b+3328, b+464, b+448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ci
	goto f
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))))
	aB = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = av
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(v)
	j = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_add(j, float64(1))
	if v == 72 {
		goto W
	}
	if v != 0 {
		goto X
	}
	Fn3694(m, 42, 85048)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Q = base.I32_wrap_i64(ag)
	R = base.I32_wrap_i64(y)
	if R&-129 != 67 {
		goto Y
	}
	if Q&-129 == 67 {
		goto Z
	}
Y:
	if R != Q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(z) == base.I32_trunc_sat_f64_u(ay) {
		goto q
	}
	goto b
Z:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	a8 = Fn3787(m, b+336, b+320)
	a = m.M
	if a8 == 0 {
		goto b
	}
	goto q
S:
	S = base.I32_wrap_i64(ah)
	T = base.I32_wrap_i64(ai)
	if T&-129 != 67 {
		goto aa
	}
	if S&-129 == 67 {
		goto ab
	}
aa:
	if T != S {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aA) != base.I32_trunc_sat_f64_u(az) {
		goto b
	}
	goto r
ab:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	ba = Fn3787(m, b+288, b+272)
	a = m.M
	if ba == 0 {
		goto b
	}
	goto r
s:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c8
	e = base.F64_add(e, float64(1))
	goto m
X:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c4
	Fn1764(m, b+3328, b+112, b+96, b+80)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c6
	goto s
W:
	if base.F64_gt(j, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto t
	}
	p = base.I32_trunc_sat_f64_u(j)
ac:
	if 2147483646 < uint32(p) {
		goto u
	}
	if base.F64_ne(j, base.F64_convert_i32_u(p)) != 0 {
		goto u
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	Fn3771(m, base.I32_trunc_sat_f64_u(aB), p, b+128)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cQ
ad:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cY
	goto s
t:
	if base.F64_gt(j, float64(0)) != 0 {
		goto ae
	}
	U = 0
af:
	p = U
	goto ac
ae:
	U = -1
	goto af
u:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	Fn1764(m, b+960, b+176, b+160, b+144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ad
M:
	Fn3694(m, 42, 85048)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aC))
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
	am = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	an = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	df = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = df
	Fn1677(m, b+3328, b+544, b+528, b+512)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto j
B:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto C
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bC, b, bD, bE, g, bF, P, Q, A, q, bG, bH, bI, bJ, f, bK int32
	var r, R, S, bL, T, bM, U, V, bN, c, bO, bP, bQ, W, X, bR int32
	var Y, Z, bS, bT, bU, bV, bW, bX, aa, bY, s, bZ, ab, ac, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, ad, ae, b8, af, ag, o, B, b9, e, ah int32
	var ca, ai, C, cb, cc, cd, ce, cf, cg, ch, aj, ci, cj, ck, ak, cl int32
	var D, al, am, cm, an, cn, E, ao, ap, co, F, aq, ar, as, G, t int32
	var cp, cq, cr, cs, l, ct, at, u, au, cu, cv, av, cw, aw, ax, j int32
	var cx, ay, cy, cz, az, n, cA, aA, cB, cC, cD, cE, cF, aB, aC, aD int32
	var H, v, cG, cH, cI, p, w, aE, cJ, cK, cL, cM, cN int32
	var d, aF, aG, x, y, cO, cP, aH, cQ, cR, cS, cT, aI, aJ, cU, cV int64
	var cW, cX, aK, cY, cZ, c0, aL, c1, c2, c3, c4, c5, c6, aM, c7, c8 int64
	var I, c9, da, db, aN, aO, dc, dd, aP, de, df, J, dg, dh, di, dj int64
	var dk, dl, dm, aQ, dn, aR, aS, aT, aU, do, dp, K, aV, aW, dq, aX int64
	var k, aY, aZ, a0, a1, dr, ds, dt, du, dv, dw, a2, a3, dx, dy, a4 int64
	var a5, a6, a7, a8, L, a9, ba, bb, bc, N, bd, be, dz, dA, z, dB int64
	var dC, dD, dE, dF, dG, bf, dH, dI, dJ, dK, dL, dM, dN, bg, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, bh, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, bi int64
	var ec, h, i, bj, bk, bl, bm, ed, bn, bo, ee, bp, ef, bq, br, bs float64
	var eg, eh, bt, bu, bv, bw, ei, O, bx, ej, ek, el, by, bz, bA, em float64
	var bB, en, eo, ep float64
	bC = m.G0
	b = bC - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bD-(b+1040)) < 131073 {
		goto k
	}
	Fn1427(m, b+1040)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
k:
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = 12
	P = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[12]))))
	A = P * bF
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	if uint32(bG) <= uint32(q) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))) = q + Q
	bH = *(*int32)(unsafe.Add(a, _consts[15]))
	bI = 37
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(q)>>4)))) = uint8(bI)
	f = q
z:
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bK+f))) = l1
	r = f + 32
	R = 0
A:
	S = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bL + r
	*(*uint8)(unsafe.Add(a, uint32(T+-16))) = uint8(S)
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(T+-24))) = aF
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bM + r
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(U+-8))) = aF
	V = R + 2
	if 6 != V {
		r = r + 32
		R = V
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bN+f)+4)) = 6
	c = g + f
	ec = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ec
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto B
	}
	Fn3723(m, f)
	a = m.M
B:
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = h
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto C
	}
	Fn3723(m, f)
	a = m.M
C:
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = i
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto D
	}
	Fn3723(m, f)
	a = m.M
D:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cP
	bO = Fn3786(m, b+728, 101800, 6)
	a = m.M
	if bO == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aH+-1) {
		goto E
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l4)))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto l
	}
b:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	m.G0 = b + 3088
	return
a:
	return
y:
	bJ = Fn3696(m, Q, 37)
	a = m.M
	f = bJ
	goto z
e:
	Fn3694(m, 42, 86776)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 87936)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	Fn3806(m, b+1024, b+696, 147208, 1209536)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bl = *(*float64)(unsafe.Add(a, uint32(l6)))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if aJ != 1 {
		goto F
	}
	if aI != 1 {
		goto b
	}
	if base.F64_eq(bm, bl) != 0 {
		goto f
	}
	goto b
E:
	if aH == 0 {
		goto b
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cR
	bP = Fn3680(m, b+712)
	a = m.M
	if bP == 0 {
		goto b
	}
	goto l
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	Z = g + Y
	ed = *(*float64)(unsafe.Add(a, uint32(Z)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ed
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aK
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cY
	Fn2471(m, b+992, b+648, b+632)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aL+-1) {
		goto G
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		goto g
	}
n:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c4
	Fn3806(m, b+976, b+600, 101344, 1209608)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c6
	Fn475(m, b+864, bV, b+584)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ee
	if uint32(base.I32_wrap_i64(aM)) < 3 {
		goto H
	}
	Fn3723(m, f)
	a = m.M
H:
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c8
	Fn3806(m, b+864, b+568, 138408, 1209680)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = I
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c9
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bp
	aa = base.I32_wrap_i64(I)
	if uint32(aa) < 3 {
		s = aa
		bq = bp
		goto I
	}
	Fn3723(m, f)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ef = *(*float64)(unsafe.Add(a, uint32(c)+40))
	s = bY
	bq = ef
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto J
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto o
	}
c:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(af)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	ag = g + af
	ej = *(*float64)(unsafe.Add(a, uint32(ag)+2504))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ej
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+2512)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dq
	o = b + 832
	B = b + 376
	b9 = m.G0
	e = b9 - 48
	m.G0 = e
	ah = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ah == 6 {
		goto K
	}
	if ah != 33 {
		goto L
	}
	ca = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	ek = *(*float64)(unsafe.Add(a, uint32(B)))
	C = ai + base.I32_trunc_sat_f64_u(ek)
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if cb == ca {
		goto M
	}
	cc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cc != 0 {
		goto N
	}
M:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aX
d:
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aZ
	Fn1891(m, o, e)
	a = m.M
p:
	m.G0 = e + 48
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(a1+-1) {
		goto O
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto q
	}
	goto e
F:
	W = base.I32_wrap_i64(aI)
	X = base.I32_wrap_i64(aJ)
	if X&-129 != 67 {
		goto P
	}
	if W&-129 == 67 {
		goto Q
	}
P:
	if X != W {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bm) == base.I32_trunc_sat_f64_u(bl) {
		goto f
	}
	goto b
Q:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cX
	bR = Fn3787(m, b+680, b+664)
	a = m.M
	if bR == 0 {
		goto b
	}
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
	goto n
G:
	if aL == 0 {
		goto g
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c2
	bT = Fn3680(m, b+616)
	a = m.M
	if bT != 0 {
		goto n
	}
	goto g
o:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	eg = *(*float64)(unsafe.Add(a, uint32(c)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eg
	ac = g + ab
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+1232)))
	eh = *(*float64)(unsafe.Add(a, uint32(ac)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aN
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aO
	dd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dd
	Fn2471(m, b+960, b+536, b+520)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aP+-1) {
		goto R
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto h
	}
r:
	J = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = J
	dg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dg
	if 1 < uint64(J+-1) {
		goto S
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto s
	}
t:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ei = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	dn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dn
	Fn3806(m, b+928, b+440, 157944, 1209824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aS
	aT = 4683048171360747520
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	do = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	Fn2464(m, b+864, b+424, b+408, b+392)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
T:
	O = *(*float64)(unsafe.Add(a, uint32(b)+864))
	K = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = K
	*(*float64)(unsafe.Add(a, uint32(l3))) = O
	ad = base.I32_wrap_i64(K)
	if ad == 7 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 4607182418800017408
V:
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = O
	if uint32(ad) < 3 {
		goto W
	}
	Fn3723(m, f)
	a = m.M
W:
	b8 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(b8)
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aV
	Fn3723(m, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aV
	goto c
J:
	if s&255 == 0 {
		goto c
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = db
	bZ = Fn3680(m, b+552)
	a = m.M
	if bZ == 0 {
		goto c
	}
	goto o
h:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 0
	goto r
R:
	if aP == 0 {
		goto h
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = df
	b1 = Fn3680(m, b+504)
	a = m.M
	if b1 != 0 {
		goto r
	}
	goto h
s:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dk
	Fn3806(m, b+944, b+472, 120952, 1209752)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dm
	Fn475(m, b+864, b4, b+456)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto T
S:
	if J == 0 {
		goto t
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = di
	b2 = Fn3680(m, b+488)
	a = m.M
	if b2 == 0 {
		goto t
	}
	goto s
U:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	ae = base.I32_trunc_sat_f64_u(O)
	if ae != 0 {
		goto X
	}
	bx = float64(0)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bx
	if ae == 0 {
		goto c
	}
	goto V
X:
	bx = float64(1)
	goto Y
K:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	el = *(*float64)(unsafe.Add(a, uint32(B)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+base.I32_trunc_sat_f64_u(el))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[16]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(cg)>>4) & 1)
	goto p
L:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto p
N:
	cd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(ai+cd)))
	if k == 0 {
		aY = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aY
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aY
		goto d
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
		goto d
	}
	if k&4398046511104 != 0 {
		Fn3675(m, e+32, k)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
q:
	aj = b + 864
	Fn1511(m, aj, 4)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	Fn3806(m, aj, b+344, 376, 1209896)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a3
	dx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn1786(m, b+864, b+328, b+312)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = -2190227162529792
	a4 = -536561674253344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a4
	a5 = x + -1
	if 3 < uint64(a5) {
		goto i
	}
	switch base.I32_wrap_i64(a5) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto Z
	}
	a6 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(a6) {
		goto aa
	}
	a7 = a6
ab:
	L = a7
u:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = L
	a9 = y + -1
	if 3 < uint64(a9) {
		goto j
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ac
	}
	ba = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ba) {
		goto ad
	}
	bb = ba
ae:
	N = bb
v:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	dz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	Fn2513(m, b+864, b+296, b+280, b+264, 5, b+792)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+864))
	F = *(*int32)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bA
	if uint32(F) < 3 {
		goto af
	}
	Fn3723(m, f)
	a = m.M
af:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	if z == 0 {
		goto m
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aq = base.I32_trunc_sat_f64_u(em)
	if z != 7 {
		goto ag
	}
	if aq == 0 {
		goto m
	}
ag:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[12]))))
	G = ar * 12
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	cp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	if uint32(cp) <= uint32(t) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13]))) = t + as
	cq = *(*int32)(unsafe.Add(a, _consts[15]))
	cr = 72
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(t)>>4)))) = uint8(cr)
	l = t
ai:
	ct = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	u = at + l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	au = l + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, at+au, int32(0), int32(32))
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	av = Fn3674(m, cu, 6)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = av + cw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aw))) = cv + 918
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 6
	bB = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bB
	dC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dD
	ax = 3
	Fn1511(m, b+864, ax)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dF
	en = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = g + base.I32_trunc_sat_f64_u(en)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	cx = 1543
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(cx)
	eo = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = eo
	dG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(dG)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if ay != 0 {
		goto aj
	}
	cy = Fn3774(m, 158528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+776)) = base.F64_convert_i32_u(cy)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	dH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dJ
	Fn2020(m, b+864, b+248, 1067624, b+232)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
ak:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dL
	Fn3771(m, l, 0, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+l))) = 1
	az = 2
	Fn1511(m, b+864, az)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dN
	ep = *(*float64)(unsafe.Add(a, uint32(b)+944))
	n = g + base.I32_trunc_sat_f64_u(ep)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(F)
	cA = 72
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cA)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(l)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = bA
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if aA != 0 {
		goto al
	}
	cB = Fn3774(m, 158568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+760)) = base.F64_convert_i32_u(cB)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	dO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dQ
	Fn2020(m, b+864, b+200, 1067696, b+184)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
am:
	if base.I32_wrap_i64(z) != 72 {
		goto an
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g+aq)+12))
	if cD == 0 {
		goto ao
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	Fn3806(m, b+896, b+104, 88560, 1212632)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	Fn2464(m, b+912, b+88, b+72, b+56)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
O:
	if a1 == 0 {
		goto e
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ds
	ch = Fn3680(m, b+360)
	a = m.M
	if ch == 0 {
		goto e
	}
	goto q
i:
	L = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
Z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
ap:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	am = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aq:
	L = base.I64_extend_i32_u(am) | -2212217395085312
	goto u
aa:
	a7 = 9221120237041090560
	goto ab
w:
	ck = 0
	ak = Fn3674(m, ck, 4)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	D = ak + cl
	a8 = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(h, float64(0))
	if uint64(a8) < 4294967296 {
		goto ar
	}
	al = 2
as:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = al
	am = ak
	goto aq
ar:
	al = 1
	goto as
j:
	N = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
ac:
	if base.F64_ge(i, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
at:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
au:
	N = base.I64_extend_i32_u(ap) | -2212217395085312
	goto v
ad:
	bb = 9221120237041090560
	goto ae
x:
	cm = 0
	an = Fn3674(m, cm, 4)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	E = an + cn
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(i, float64(0))
	if uint64(bc) < 4294967296 {
		goto av
	}
	ao = 2
aw:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ao
	ap = an
	goto au
av:
	ao = 1
	goto aw
ah:
	cs = Fn3696(m, as, 72)
	a = m.M
	l = cs
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ay)
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aA)
	goto am
an:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d5
	Fn3806(m, b+880, b+168, 88560, 1676888)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d8
	Fn2464(m, b+864, b+152, b+136, b+120)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
ao:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aC = 72
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[12]))))
	H = aB * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	cG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	if uint32(cG) <= uint32(v) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13]))) = v + aD
	cH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(cH+int32(uint32(v)>>4)))) = uint8(aC)
	p = v
ay:
	w = g + p
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p + 16
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d0
	Fn3768(m, p, aE, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = base.F64_convert_i32_u(p)
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d1
	Fn1774(m, b+912, b+24, b+8)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
ax:
	cI = Fn3696(m, aD, aC)
	a = m.M
	p = cI
	goto ay
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var am, a, an, ao, ap, o, p, aq, ar, as, f, at, q, r, s, g int32
	var t, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, u, v int32
	var aH, aI, aJ, aK, h, aL, aM, aN, i, aO, aP, aQ, j, aR, aS, aT int32
	var aU, aV, k, aW, aX, aY, aZ, w, a0, a1, l, a2, a3, a4 int32
	var c, a5, a6, a7, x, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, y int64
	var bi, bj, z, bk, bl, A, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, B, C int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, D, bY int64
	var E, bZ, b0, F, b1, b2, G, b3, b4, H, I, b5, b6, b7, J, b8 int64
	var b9, K, ca, cb, L, N, cc, cd, O, ce, cf, cg, P, ch, ci, Q int64
	var cj, ck, R, S, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var T, cx, U, V, cy, cz, cA, cB, cC, cD, W, X, cE, cF, cG, cH int64
	var cI, cJ, Y, cK, cL, cM, cN, cO, cP, Z, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, aa, cY, cZ, ab, c0, c1, ac, c2, c3, ad, c4, c5, ae, c6 int64
	var c7, af int64
	var ag, e, c8, c9, da, db, dc, d, ah, dd, de, ai, aj, df, dg, dh float64
	var n, ak, al, di, dj, dk, dl, dm, dn, do, dp, dq, dr float64
	am = m.G0
	a = am - 3376
	m.G0 = a
	if 33030144 <= uint32(a+1312) {
		goto k
	}
	an = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(an-(a+1312)) < 131073 {
		goto k
	}
	Fn1427(m, a+1312)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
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
	a5 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if a5 == 1 {
		o = l4
		goto w
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a7
	Fn1523(m, a+3360, a+928)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = a + 3360
w:
	ag = *(*float64)(unsafe.Add(b, uint32(o)))
	e = base.F64_sub(float64(120), base.F64_add(ag, ag))
	c8 = *(*float64)(unsafe.Add(b, uint32(l3)))
	p = base.I32_trunc_sat_f64_u(c8)
	x = int64(*(*uint32)(unsafe.Add(b, uint32(l3)+8)))
	if x != 7 {
		goto l
	}
	if p != 0 {
		goto l
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a9
	Fn567(m, a+1296, a+112)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bb
	Fn570(m, a+1280, l1, a+96, e)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if bc != 1 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if bd != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	da = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_add(c9, da)
c:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c5
x:
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ae
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c7
	af = 4684238942453628928
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = af
	*(*int64)(unsafe.Add(b, uint32(a))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	Fn1710(m, l0, a+16, a)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
n:
	m.G0 = a + 3376
	return
a:
	return
l:
	q = base.I32_wrap_i64(x)
	if q&-129 != 67 {
		goto y
	}
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	s = r + p
	dc = *(*float64)(unsafe.Add(b, uint32(l2)))
	g = r + base.I32_trunc_sat_f64_u(dc)
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	d = float64(0)
z:
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	bk = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bl
	Fn2465(m, a+3360, a+784)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	A = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = ah
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if bm != 1 {
		goto o
	}
	if A != 1 {
		goto o
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	if base.F64_lt(dd, ah) != 0 {
		goto p
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = d
	n = base.F64_convert_i32_u(base.F64_gt(d, base.F64_add(e, float64(-8))) & base.F64_gt(d, float64(10)))
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = n
	ak = float64(0)
	if base.F64_gt(n, ak)|base.F64_lt(n, ak) != 1 {
		goto A
	}
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = I
	al = base.F64_add(d, float64(-8))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = al
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = I
	Fn2470(m, a+1248, a+592, a+576)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+1256))
	if i < 6 {
		goto d
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(di) == 0) != 0 {
		goto d
	}
	if i|128 == 195 {
		goto d
	}
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = J
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = b9
	K = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	Fn1765(m, a+1232, a+560, a+544)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
B:
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = L
	N = 4684402494808260608
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = L
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cd
	Fn1710(m, l2, a+528, a+512)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = O
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = al
	ce = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = O
	Fn2470(m, a+1200, a+496, a+480)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+1208))
	if j < 6 {
		goto e
	}
	dj = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dj) == 0) != 0 {
		goto e
	}
	if j|128 == 195 {
		goto e
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = P
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ci
	Q = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = P
	Fn1765(m, a+1184, a+464, a+448)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
C:
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = R
	S = 4684402494808260608
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = R
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cm
	Fn1710(m, l3, a+432, a+416)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
A:
	cn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = co
	Fn567(m, a+1296, a+400)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cq
	Fn570(m, a+1280, l1, a+384, e)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if cr != 1 {
		goto q
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if cs != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	dk = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_add(dk, dl)
f:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cD
D:
	W = 4684238942453628928
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = X
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = X
	Fn1710(m, a+3360, a+304, a+288)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cJ
	Fn568(m, a+3360, a+272)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = Y
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if cL != 1 {
		goto r
	}
	if Y != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	dn = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	do = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_add(dn, do)
	w = 1
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = e
	cR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cS
	Fn570(m, a+1168, l1, a+224, e)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if w == 0 {
		goto s
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	if cT != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	dp = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	dq = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_add(dp, dq)
g:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c1
t:
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ac
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c3
	ad = 4684238942453628928
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ac
	Fn1710(m, l0, a+144, a+128)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto n
m:
	be = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bh
	Fn1974(m, a+1264, a+80, a+64)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+1272))
	if f < 6 {
		goto c
	}
	db = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(db) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = y
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bj
	z = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	Fn1765(m, a+1248, a+48, a+32)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto x
y:
	bO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bP
	Fn566(m, a+1296, a+912)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bR
	Fn570(m, a+1280, l1, a+896, e)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if bS != 1 {
		goto u
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if bT != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	df = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_add(df, dg)
h:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = b2
F:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = G
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = b4
	H = 4684238942453628928
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = G
	Fn1710(m, l0, a+816, a+800)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto n
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = d
	if t != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	ax = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(ax)
H:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if bt != 1 {
		goto I
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.F64_lt(d, de) == 0 {
		goto b
	}
J:
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = d
	if q != 195 {
		goto i
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(b, uint32(s)))
	if base.F64_lt(d, base.F64_convert_i32_s(aB)) == 0 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(s+base.I32_trunc_sat_f64_u(d))+4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(aC)
K:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = d
	if t != 195 {
		goto j
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(b, uint32(g)))
	if base.F64_lt(d, base.F64_convert_i32_s(aE)) == 0 {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(d))+4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(aF)
L:
	ai = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	B = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	aj = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	C = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if C != 1 {
		goto M
	}
	if B != 1 {
		goto b
	}
	if base.F64_ne(ai, aj) != 0 {
		goto b
	}
v:
	d = base.F64_add(d, float64(1))
	goto z
o:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bq
	av = Fn3800(m, a+768, a+752)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto b
	}
	goto p
G:
	br = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bs
	Fn2465(m, a+1264, a+736)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto H
I:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bx
	az = Fn3800(m, a+720, a+704)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != -1 {
		goto b
	}
	goto J
i:
	by = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bB
	Fn2462(m, a+3360, a+688, a+672)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bD
	goto K
j:
	bG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bJ
	Fn2462(m, a+1216, a+656, a+640)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
M:
	u = base.I32_wrap_i64(B)
	v = base.I32_wrap_i64(C)
	if v&-129 != 67 {
		goto N
	}
	if u&-129 == 67 {
		goto O
	}
N:
	if v != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(aj) {
		goto b
	}
	goto v
O:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bN
	aH = Fn3787(m, a+624, a+608)
	b = m.M
	if aH == 0 {
		goto b
	}
	goto v
u:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bX
	Fn1974(m, a+3360, a+880, a+864)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = D
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bY
	h = base.I32_wrap_i64(D)
	if h < 6 {
		goto h
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dh) == 0) != 0 {
		goto h
	}
	if h|128 == 195 {
		goto h
	}
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = E
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b0
	F = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = E
	Fn1765(m, a+1248, a+848, a+832)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto F
d:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cb
	goto B
e:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ck
	goto C
q:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cw
	Fn1974(m, a+3360, a+368, a+352)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = T
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cx
	k = base.I32_wrap_i64(T)
	if k < 6 {
		goto f
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dm) == 0) != 0 {
		goto f
	}
	if k|128 == 195 {
		goto f
	}
	U = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = V
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = V
	Fn1765(m, a+3360, a+336, a+320)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cB
	goto D
r:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cP
	Fn1974(m, a+3360, a+256, a+240)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = Z
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cQ
	w = base.B2i32(Z == 1)
	goto E
s:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cX
	Fn1974(m, a+1152, a+208, a+192)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+1160))
	if l < 6 {
		goto g
	}
	dr = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dr) == 0) != 0 {
		goto g
	}
	if l|128 == 195 {
		goto g
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aa
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cZ
	ab = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aa
	Fn1765(m, a+1136, a+176, a+160)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var n, aZ, b, O, s, j, t, u, P, a0, a1, Q, R, G, v, a2 int32
	var a3, a4, a5, h, a6, w, S, T, a7, U, a8, V, W, a9, k, d int32
	var ba, X, bb, H, x, bc, Y, Z, bd, be, aa, I, J, o, ab, bf int32
	var bg, ac, bh, ad, bi, ae, af, e, g, f, c, ag, bj, bk, y, ah int32
	var bl, ai, aj, l, bm, ak, bn, bo, bp, bq, br, al, am, K, z, bs int32
	var bt, bu, bv, p, bw, an, A, ao, bx, by, bz, bA, ap, bB, aq, bC int32
	var ar, bD, as, bE, bF, bG, bH, bI, bJ, at, bK, au, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, av, aw, L, ax, ay, bX, N, bY int32
	var bZ, b0, b1, b2 int32
	var i, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b3, b4, b5, b6, b7 int64
	var aJ, B, aK, aL, aM, aN, b8, aO, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, aP, ci, cj, ck, cl, cm, cn, co, cp, q, aQ, cq, cr, cs, ct int64
	var cu, cv, aR, aS, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, r, aT int64
	var cG, cH, cI, cJ, aU, aV, aW, aX, cK, cL, cM, cN, cO, cP, C, cQ int64
	var cR, D, cS, cT, E, cU, cV, F, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, aY, da, db, dc, dd float64
	var de float64
	_, _, _, _, _ = bc, be, bf, bO, bQ
	n = 0
	aZ = m.G0
	b = aZ - 3024
	m.G0 = b
	O = -1
	s = n
	j = n
	t = n
	u = n
	P = n
j:
	if O == 1 {
		e = s
		g = j
		f = t
		c = u
		ag = P
		goto c
	}
	if 33030144 <= uint32(b+960) {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a0-(b+960)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = u
	Fn1427(m, b+960)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = u
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[12]))))
	G = Q * 12
	v = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	if uint32(a2) <= uint32(v) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13]))) = v + R
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = 37
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(v)>>4)))) = uint8(a4)
	h = v
l:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6+h))) = l1
	w = h + 32
	S = 0
m:
	T = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	U = a7 + w
	*(*uint8)(unsafe.Add(a, uint32(U+-16))) = uint8(T)
	az = 0
	*(*int64)(unsafe.Add(a, uint32(U+-24))) = az
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	V = a8 + w
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(V+-8))) = az
	W = S + 2
	if 12 != W {
		w = w + 32
		S = W
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a9+h)+4)) = 12
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + h
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cZ
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
n:
	c0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = c0
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
o:
	c1 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = c1
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(aC)
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
p:
	c2 = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = c2
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
q:
	c3 = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = c3
	aE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(aE)
	if uint32(base.I32_wrap_i64(aE)) < 3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
r:
	c4 = *(*float64)(unsafe.Add(a, uint32(l9)))
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = c4
	aF = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(aF)
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
s:
	c5 = *(*float64)(unsafe.Add(a, uint32(l10)))
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = c5
	aG = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
t:
	c6 = *(*float64)(unsafe.Add(a, uint32(l11)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = c6
	aH = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
u:
	c7 = *(*float64)(unsafe.Add(a, uint32(l12)))
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = c7
	aI = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(aI)
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b4
	Fn3806(m, b+928, b+536, 96928, 1492496)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if b5 != 1 {
		goto w
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.F64_eq(c8, float64(9)) != 0 {
		H = l3
		goto x
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	X = b + 896
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	Fn3806(m, X, b+520, 156784, 1492568)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	H = X
x:
	aJ = *(*int64)(unsafe.Add(a, uint32(H)))
	B = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aJ
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	x = base.I32_wrap_i64(B)
	if uint32(x) < 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	Fn3723(m, h)
	a = m.M
y:
	bc = 0
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = Z
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	if Y < bd {
		ad = Z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = h
	be = 0
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	if aa <= I {
		ab = I
		goto z
	}
	J = I
A:
	if J != 0 {
		goto B
	}
	o = 8
C:
	if o < aa {
		J = o
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = o
	ab = o
z:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = Fn1423(m, bg, ab*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = ac
	if ac != 0 {
		goto D
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 3024
	return
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
a:
	bW = int32(m.ExcTag)
	cY = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bW == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
c:
	if ag != 0 {
		goto H
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	Fn3806(m, b+816, b+376, 207720, 1492640)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bk = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = Fn3674(m, bk, 6)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = ah + bl
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ai))) = y + 999
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	aY = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aY
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	da = *(*float64)(unsafe.Add(a, uint32(l4)))
	aj = 2
	Fn1511(m, b+848, aj)
	a = m.M
	db = *(*float64)(unsafe.Add(a, uint32(b)+848))
	l = f + base.I32_trunc_sat_f64_u(db)
	bm = 6
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(b8)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = da
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aY
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	if ak != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bn = Fn3774(m, 207952)
	a = m.M
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	Fn2020(m, b+784, b+360, 1080872, b+344)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ch
	Fn2464(m, b+880, b+328, b+312, b+296)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(e)+136)) = dc
	aP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(aP)
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3723(m, c)
	a = m.M
K:
	if g != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3694(m, 42, 85048)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
k:
	a5 = Fn3696(m, R, 37)
	a = m.M
	h = a5
	goto l
e:
	bi = *(*int32)(unsafe.Add(a, _consts[24]))
	ae = bi + ad*164 + -164
	af = b + 556
	if af == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	e = d
	g = x
	f = k
	c = h
	ag = 0
	goto c
D:
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	ad = bh
	goto e
B:
	o = J << 1
	goto C
M:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bR + -1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	Fn2475(m, b+656, b+504, b+488)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = D
	Fn2475(m, b+624, b+472, b+456)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cU = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	Fn2475(m, b+592, b+440, b+424)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	Fn2475(m, b+560, b+408, b+392)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto E
I:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ak)
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	ci = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	Fn1559(m, b+768, b+280, 207984, b+264, 1495088, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	al = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[12]))))
	K = al * 12
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	if uint32(bs) <= uint32(z) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13]))) = z + am
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	bu = 72
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(z)>>4)))) = uint8(bu)
	p = z
O:
	bw = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	A = an + p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	ao = p + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	base.MemoryFill(m, an+ao, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(f+p))) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = base.F64_convert_i32_u(p)
	bx = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3723(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cp
	Fn3806(m, b+752, b+248, 207792, 1495160)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = q
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
	if q == 0 {
		goto P
	}
	if q != 7 {
		goto g
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(dd) != 0 {
		goto g
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3694(m, 42, 87936)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
N:
	bv = Fn3696(m, am, 72)
	a = m.M
	p = bv
	goto O
g:
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bA = 0
	ap = Fn3674(m, bA, 6)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = ap + bB
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aq))) = y + 1001
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(ap)
	bC = 0
	ar = Fn3674(m, bC, 6)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	as = ar + bD
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(as))) = y + 1002
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(ar)
	if base.I32_wrap_i64(q) != 32 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	Fn1899(m, b+736, b+152, b+136, b+120)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	Fn3806(m, b+704, b+104, 177168, 1497104)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = r
	if r == 0 {
		goto S
	}
	if r != 7 {
		goto h
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(de) != 0 {
		goto h
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	Fn3694(m, 42, 87936)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
Q:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	Fn3806(m, b+832, b+232, 47120, 1694456)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cD
	Fn2469(m, b+720, b+216, b+200, b+184, b+168)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto R
h:
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	bJ = 0
	at = Fn3674(m, bJ, 6)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	au = at + bK
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(au))) = y + 1003
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(at)
	if base.I32_wrap_i64(r) != 32 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	cG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	Fn1574(m, b+864, b+24, b+8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
U:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bP + -1
	goto f
T:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn3806(m, b+688, b+88, 56920, 1694528)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3012)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3016)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3020)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	Fn2464(m, b+864, b+72, b+56, b+40)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto U
F:
	av = int32(cY)
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(av+4)))
	L = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = b + 556
	ay = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ay == 0 {
		goto i
	}
	if ax == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if bX == ax {
		goto V
	}
	N = 0
W:
	if N != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(b)+3020))
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+3016))
		b0 = *(*int32)(unsafe.Add(a, uint32(b)+3012))
		b1 = *(*int32)(unsafe.Add(a, uint32(b)+3008))
		O = N
		s = b0
		j = b1
		t = bZ
		u = bY
		P = aw
		goto j
	}
	Fn21(m, L, aw)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	N = ay
	goto W
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aj, b, ak, al, am, an, n, ao, ap, aq, ar, as, at, au, o, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, p, aJ, aK int32
	var aL, aM, q, r, aN, aO, aP, aQ, aR, aS, s, t, u, v, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg int32
	var c, bh, bi, w, bj, bk, bl, bm, bn, bo, bp, x, bq, br, bs, bt int64
	var bu, bv, y, bw, z, A, g, e, bx, by, bz, bA, bB, bC, h, B int64
	var C, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, D int64
	var b7, b8, b9, ca, E, F, cb, cc, i, G, cd, ce, f, cf, cg, ch int64
	var ci, cj, H, ck, cl, cm, cn, co, cp, cq, cr, I, J, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, K, L, cC, cD, cE, cF, cG, N, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, O, P, da, db int64
	var Q, R, dc, dd, de, df, S, T, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, U, V int64
	var dK, W, j, X, Y, dL, dM, Z, aa, dN, dO, k, ab, ac, dP, dQ float64
	var ad, ae, af, ag, d, ah, l, ai float64
	aj = m.G0
	b = aj - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1360)) < 131073 {
		goto g
	}
	Fn1427(m, b+1360)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	c = 0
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
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 7 {
		goto h
	}
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dK) != 0 {
		goto h
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bi
	Fn3806(m, b+1328, b+576, 86568, 1636136)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = w
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bj
	n = base.I32_wrap_i64(w)
	if n != 33 {
		goto l
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bl
	Fn1896(m, b+1216, b+560)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	ao = Fn3786(m, b+544, 26696, 8)
	a = m.M
	j = base.F64_convert_i32_s(ao)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = j
	if base.F64_eq(j, float64(0)) != 0 {
		goto c
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	Fn754(m, b+3440, b+528)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(x+-1) {
		goto n
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto d
	}
c:
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = db
	Fn3806(m, b+3440, b+464, 86568, 1637144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = df
	Fn3806(m, b+1264, b+448, 123240, 1637216)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dp
	Fn1378(m, l2, l1, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dt
	Fn3806(m, b+3440, b+336, 88000, 1637288)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dv
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if a8 == 0 {
		goto o
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dz
	Fn1559(m, b+1296, b+320, 88000, b+304, 1637360, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba == 0 {
		goto p
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dD
	Fn1559(m, b+3440, b+288, 5712, b+272, 1637432, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dF
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc == 0 {
		goto q
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dJ
	Fn1559(m, b+3440, b+256, 146088, b+240, 1637504, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
e:
	m.G0 = b + 3456
	return
a:
	return
q:
	Fn3694(m, 42, 85048)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3694(m, 42, 85048)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 0 {
		goto r
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = K
	L = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = L
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	Fn1777(m, b+1232, b+800, b+784, -1554927784)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if cE == 1 {
		s = b + 1232
		goto s
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	Fn1523(m, b+3424, b+768)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = b + 3424
s:
	d = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
u:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	v = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_s(u | v)
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	Fn1559(m, b+3440, b+752, 48512, b+736, 1637936, v)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cP
	Fn1154(m, l2, l1, b+720, b+704)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	Fn3806(m, b+3440, b+688, 88000, 1638008)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if aW == 0 {
		goto v
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cZ
	Fn1559(m, b+1296, b+672, 88000, b+656, 1638080, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto w
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c3
	Fn1559(m, b+3440, b+640, 5712, b+624, 1638152, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c9
	Fn1559(m, b+3440, b+608, 146088, b+592, 1638224, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto e
x:
	Fn3694(m, 42, 85048)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b0
	Fn3806(m, b+1328, b+1088, 146088, 1637576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b6
	Fn1373(m, b+1168, l1, b+1072, b+1056)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(D+-1) {
		goto y
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto f
	}
	goto b
l:
	if n == 6 {
		goto z
	}
	W = float64(0)
A:
	j = W
	goto m
z:
	W = float64(1)
	goto A
d:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	Fn3806(m, b+1312, b+496, 91216, 1636208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if as != 0 {
		goto c
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(dL) != 0 {
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	Fn3806(m, b+3440, b+480, 93056, 1636280)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bw
	if base.I32_wrap_i64(y) != 7 {
		goto c
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(dM) != 0 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = A
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	o = au + l1
	aa = *(*float64)(unsafe.Add(a, uint32(o)+120))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	if g != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		h = z
		k = Z
		goto i
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = g
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	Fn2464(m, b+3440, b+224, b+208, b+192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+3448))
	if aw != 0 {
		goto C
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	if base.I32_trunc_sat_f64_u(dN) == 0 {
		h = z
		k = Z
		goto i
	}
C:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	Fn3806(m, b+3424, b+176, 91560, 1361024)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	h = bC
	k = dO
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l4))) = k
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay == 0 {
		goto x
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	C = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = C
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	Fn1559(m, b+3440, b+160, 86328, b+144, 1636352, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bK
	Fn1559(m, b+1296, b+128, 86568, b+112, 1636424, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	Fn363(m, b+3440, l1, b+96, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	Fn1372(m, l0, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
n:
	if x == 0 {
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	aq = Fn3680(m, b+512)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto d
f:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	Fn3806(m, b+3440, b+1024, 159616, 1637648)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = E
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cc
	Fn3806(m, b+3440, b+1008, 93056, 1637720)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = G
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l4))) = G
	if base.I32_wrap_i64(i) != 7 {
		goto j
	}
	dP = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dP) != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(l1)
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	p = aI + l1
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(p)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cd
	dQ = *(*float64)(unsafe.Add(a, uint32(p)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dQ
j:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ce
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cj
	Fn2469(m, b+1152, b+992, b+976, b+960, b+944)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(H+-1) {
		goto D
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto b
	}
E:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cn
	Fn3806(m, b+1312, b+912, 88000, 1637792)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cr
	Fn3806(m, b+1280, b+896, 88000, 1637864)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	I = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	J = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if J != 1 {
		goto F
	}
	if I != 1 {
		goto b
	}
	if base.F64_ne(af, ag) != 0 {
		goto b
	}
k:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cB
	Fn1106(m, l0, l1, b+848, b+832, b+816)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
y:
	if D == 0 {
		goto f
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b8
	aF = Fn3680(m, b+1040)
	a = m.M
	if aF != 0 {
		goto b
	}
	goto f
D:
	if H == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cl
	aK = Fn3680(m, b+928)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto E
F:
	q = base.I32_wrap_i64(I)
	r = base.I32_wrap_i64(J)
	if r&-129 != 67 {
		goto G
	}
	if q&-129 == 67 {
		goto H
	}
G:
	if r != q {
		goto b
	}
	if base.I32_trunc_sat_f64_u(af) != base.I32_trunc_sat_f64_u(ag) {
		goto b
	}
	goto k
H:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cv
	aN = Fn3787(m, b+880, b+864)
	a = m.M
	if aN == 0 {
		goto b
	}
	goto k
w:
	Fn3694(m, 42, 85048)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 85048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3694(m, 42, 85048)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto I
	}
	ah = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ah)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto J
	}
	ai = l
K:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
I:
	u = t
	goto u
J:
	ai = base.F64_add(l, ah)
	goto K
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, a7, b, L, u, q, v, w, N, a8, a9, O, P, E, x, ba int32
	var bb, bc, bd, d, be, y, Q, R, bf, S, bg, T, F, bh, bi, U int32
	var bj, n, e, p, bk, V, bl, W, bm, bn, X, bo, Y, Z, bp, bq int32
	var aa, G, H, s, ab, br, bs, ac, bt, ad, bu, ae, af, h, j, f int32
	var k, ag, bv, bw, bx, ah, by, bz, ai, bA, aj, bB, bC, bD, bE, bF int32
	var bG, bH, bI, ak, al, bJ, bK, bL, bM, bN, am, an, ao, I, z, bO int32
	var bP, bQ, t, A, ap, bR, bS, bT, bU, aq, bV, bW, i, l, g, o int32
	var bX, ar, bY, bZ, b0, b1, b2, as, at, b3, b4, b5, au, b6, av, b7 int32
	var b8, b9, ca, cb, cc, aw, ax, J, ay, az, cd, K, ce, cf, cg, ch int32
	var ci, cj int32
	var c, aA, aB, aC, aD, aE, ck, cl, aF, cm, cn, co, cp, cq, cr, aG int64
	var B, cs, ct, cu, cv, cw, aH, cx, cy, aI, cz, aJ, aK, cA, cB, cC int64
	var cD, cE, cF, cG, cH, aL, cI, cJ, cK, cL, cM, aM, aN, cN, cO, cP int64
	var cQ, aO, aP, aQ, cR, cS, cT, cU, cV, aR, cW, cX, cY, cZ, c0, aS int64
	var c1, c2, c3, c4, c5, aT, c6, aU, aV, aW, c7, aX, aY, aZ, a0, a1 int64
	var c8, a2, a3, c9, da, db, dc, C, dd, de, df, dg, dh, di, D, dj int64
	var dk, dl, dm, dn, do, dp, a4 int64
	var dq, dr, ds, dt, a5, du, a6, dv, dw, dx, dy, dz, dA, dB, dC, dD float64
	var dE float64
	_, _, _, _, _, _ = bo, bq, br, bD, bF, bH
	r = 0
	a7 = m.G0
	b = a7 - 3184
	m.G0 = b
	L = -1
	u = r
	q = r
	v = r
	w = r
	N = r
l:
	if L == 1 {
		h = u
		j = q
		f = v
		k = w
		ag = N
		goto d
	}
	if 33030144 <= uint32(b+1104) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+1104)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = w
	Fn1427(m, b+1104)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = w
	O = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[12]))))
	E = O * 12
	x = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	ba = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if uint32(ba) <= uint32(x) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = x + P
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	bc = 37
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(x)>>4)))) = uint8(bc)
	d = x
n:
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(be+d))) = l2
	y = d + 32
	Q = 0
o:
	R = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bf + y
	*(*uint8)(unsafe.Add(a, uint32(S+-16))) = uint8(R)
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(S+-24))) = aA
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bg + y
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(T+-8))) = aA
	F = Q + 2
	if 2 != F {
		y = y + 32
		Q = F
		goto o
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bi + d + F<<4
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(bh)
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bj+d)+4)) = 3
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	e = n + d
	dq = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dq
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	Fn3723(m, d)
	a = m.M
p:
	dr = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dr
	aC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aC)
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	Fn3723(m, d)
	a = m.M
q:
	ds = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ds
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	Fn3723(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	p = b + 1080
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	V = n + bk
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(V)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aE
	dt = *(*float64)(unsafe.Add(a, uint32(V)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ck
	Fn3806(m, b+1056, b+600, 85768, 1100240)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cl
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aF
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	W = base.I32_wrap_i64(aF)
	if W == 72 {
		goto s
	}
	if W != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		i = e
		l = p
		g = n
		o = d
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	Fn2465(m, b+912, b+584)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+920))
	du = *(*float64)(unsafe.Add(a, uint32(b)+912))
	X = base.B2i32(co != 1)
	a6 = du
u:
	if X != 0 {
		goto v
	}
	if base.F64_eq(a6, float64(0)) != 0 {
		goto w
	}
v:
	bo = 0
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = Z
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	if Y < bp {
		ad = Z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	bq = 0
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	if aa <= G {
		ab = G
		goto x
	}
	H = G
y:
	if H != 0 {
		goto z
	}
	s = 8
A:
	if s < aa {
		H = s
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = s
	ab = s
x:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = Fn1423(m, bs, ab*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = ac
	if ac != 0 {
		goto B
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 3184
	return
C:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj == 0 {
		goto D
	}
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
	goto c
h:
	goto C
a:
	cc = int32(m.ExcTag)
	dn = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cc == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
b:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = g + bX
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+336)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cT
	dz = *(*float64)(unsafe.Add(a, uint32(ar)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cV
	Fn3806(m, b+800, b+344, 85888, 1100528)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aR
	cW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cW
	if base.I32_wrap_i64(aR) != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bZ = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(dA))))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bZ)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aS
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if c1 != aS {
		goto I
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_gt(dB, float64(0)) != 0 {
		goto i
	}
J:
	dh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = di
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	dj = *(*int64)(unsafe.Add(a, uint32(l6)))
	dk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	dl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	Fn2464(m, b+640, b+280, b+264, b+248)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto h
w:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = n + bU
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aO
	dy = *(*float64)(unsafe.Add(a, uint32(aq)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dy
	if aO != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	Fn3694(m, 42, 85048)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto g
d:
	if ag != 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	Fn846(m, b+896, bv, b+56)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = f + bx
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cr
	dv = *(*float64)(unsafe.Add(a, uint32(ah)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = Fn3674(m, by, 6)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = ai + bA
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(aj))) = bz + 54
	aG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn2464(m, b+864, b+40, b+24, b+8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC == 0 {
		goto M
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bE + -1
	goto c
m:
	bd = Fn3696(m, P, 37)
	a = m.M
	d = bd
	goto n
s:
	bn = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(a5))))
	X = 0
	a6 = base.F64_convert_i32_u(bn)
	goto u
f:
	bu = *(*int32)(unsafe.Add(a, _consts[24]))
	ae = bu + ad*164 + -164
	af = b + 620
	if af == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	h = e
	j = p
	f = n
	k = d
	ag = 0
	goto d
B:
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	ad = bt
	goto f
z:
	s = H << 1
	goto A
N:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bI + -1
	cx = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	cy = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	*(*int64)(unsafe.Add(a, uint32(j))) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(ak)
	al = f + ak
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(al)+336)))
	dw = *(*float64)(unsafe.Add(a, uint32(al)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aI
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cz
	Fn3806(m, b+1040, b+536, 85888, 1100312)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bK != 72 {
		goto O
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bL = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dx))+12))
	if bL == 0 {
		goto P
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	Fn3806(m, b+976, b+456, 88560, 1100384)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	cA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cF
	Fn2464(m, b+1008, b+440, b+424, b+408)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	i = h
	l = j
	g = f
	o = k
	goto b
M:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bG + -1
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	Fn3806(m, b+960, b+520, 88560, 1669760)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cQ
	Fn2464(m, b+832, b+504, b+488, b+472)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	i = h
	l = j
	g = f
	o = k
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	am = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	an = 72
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[12]))))
	I = am * 12
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if uint32(bO) <= uint32(z) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13]))) = z + ao
	bP = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(z)>>4)))) = uint8(an)
	t = z
R:
	A = f + t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = t + 16
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	Fn3768(m, t, ap, b+392)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(t)
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = k
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	Fn1774(m, b+1008, b+376, b+360)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	i = h
	l = j
	g = f
	o = k
	goto b
Q:
	bQ = Fn3696(m, ao, an)
	a = m.M
	t = bQ
	goto R
K:
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = d
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	Fn1559(m, b+1040, b+568, 85768, b+552, 1100456, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	i = e
	l = p
	g = n
	o = d
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	Fn2465(m, b+784, b+328)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c0
	goto H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(as)
	at = g + as
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(at)+336)))
	dC = *(*float64)(unsafe.Add(a, uint32(at)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c6
	Fn3806(m, b+768, b+232, 85888, 1100600)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	Fn843(m, b+1088, b+216)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	au = g + b5
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(au)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aW
	dD = *(*float64)(unsafe.Add(a, uint32(au)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	Fn3806(m, b+944, b+200, 85888, 1100672)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if av == 72 {
		goto S
	}
	if av != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	Fn3694(m, 42, 85048)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c5
	b1 = Fn3800(m, b+312, b+296)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != -1 {
		goto J
	}
	goto i
j:
	db = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dc
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	dd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	df = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dg
	Fn2464(m, b+672, b+104, b+88, b+72)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto h
T:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a2
	Fn1559(m, b+928, b+136, 352, b+120, 1100744, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
S:
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aZ
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a0
	a1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a1
	dE = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dE))
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	Fn1677(m, b+704, b+184, b+168, b+152)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto j
E:
	aw = int32(dn)
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = b + 620
	az = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if az == 0 {
		goto k
	}
	if ay == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if cd == ay {
		goto U
	}
	K = 0
V:
	if K != 0 {
		ce = *(*int32)(unsafe.Add(a, uint32(b)+3180))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+3176))
		cg = *(*int32)(unsafe.Add(a, uint32(b)+3172))
		ch = *(*int32)(unsafe.Add(a, uint32(b)+3168))
		L = K
		u = cg
		q = ch
		v = cf
		w = ce
		N = ax
		goto l
	}
	Fn21(m, J, ax)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	K = az
	goto V
D:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto c
}
func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, b, a5, a6, a7, a8, a9, J, ba, bb, bc, K, bd, be, bf, r int32
	var bg, bh, bi, L, N, O, P, s, n, bj, bk, bl, j, o, Q, bm int32
	var R, S, T, U, t, p, bn, bo, bp, k, q, V, bq, u, W, X int32
	var e, br, Y, bs, bt, l, v, bu, d, Z, bv, aa, w, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, ab, bG, x, ac, ad, bH, bI, bJ, bK int32
	var bL, bM, bN, y, bO, bP, bQ, ae, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0 int32
	var c, af, b1, b2, b3, b4, b5, ag, ah, b6, b7, b8, b9, ca, cb, ai int64
	var aj, ak, al, am, an, ao, cc, cd, ce, cf, ap, cg, ch, ci, cj, ck int64
	var cl, cm, g, aq, cn, co, cp, cq, cr, h, ar, cs, ct, cu, as, at int64
	var au, cv, cw, cx, cy, cz, av, i, aw, ax, ay, az, cA, cB, cC, cD int64
	var cE, cF, cG, cH, aA, aB, aC, aD, aE, z, aF, aG, cI, cJ, aH, aI int64
	var aJ, aK, A, B, cK, cL, cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT int64
	var aN, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var C, D, aO, aP, aQ, c9, da, db, dc, dd, de, df, aR, dg, dh, aS int64
	var aT, E, F, di, dj, dk, dl, dm, dn, aU int64
	var aV, G, H, aW, aX, f, do, dp, aY, aZ, a0, a1, I, a2, a3, dq float64
	a4 = m.G0
	b = a4 - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5-(b+1408)) < 131073 {
		goto i
	}
	Fn1427(m, b+1408)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	a7 = Fn1861(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(a7)
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
	Fn3806(m, b+1376, b+896, 86664, 1053080)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch J {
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
		goto j
	default:
	}
	if J == 195 {
		goto j
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4673071752606121984
b:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b5
	ba = Fn3786(m, b+864, 26712, 6)
	a = m.M
	if ba == 0 {
		goto k
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	ah = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	Fn1978(m, b+1344, b+848, -199021106)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b7
	Fn3806(m, b+1328, b+832, 86680, 1090952)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if K != 33 {
		goto x
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	Fn1896(m, b+1184, b+816)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	bd = Fn3786(m, b+800, 26696, 8)
	a = m.M
	G = base.F64_convert_i32_s(bd)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = G
	if base.F64_eq(G, float64(0)) != 0 {
		goto k
	}
	ai = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	Fn1978(m, b+1168, b+784, -199021106)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	Fn3806(m, b+1168, b+768, 86680, 1091024)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = am
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = base.I32_wrap_i64(ao)
	if r != 33 {
		goto z
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	Fn1896(m, b+1136, b+752)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	bg = Fn3786(m, b+736, 26712, 6)
	a = m.M
	H = base.F64_convert_i32_s(bg)
A:
	ap = ao & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = H
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(H, float64(0)) != 0 {
		goto f
	}
	if ap != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto f
	}
B:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ch
	Fn3806(m, b+1168, b+720, 392, 1091096)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if ci&4294967167 != 67 {
		goto f
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ck
	Fn3806(m, b+1264, b+704, 392, 1091168)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	O = 72
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[12]))))
	s = N * 12
	n = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	if uint32(bj) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13]))) = n + P
	bk = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(n)>>4)))) = uint8(O)
	j = n
D:
	o = L + j
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cm
	Fn3768(m, j, Q, b+688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(j)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	Fn1657(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = L
E:
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aX
	W = 4
	Fn1511(m, b+1248, W)
	a = m.M
	f = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	X = base.I32_trunc_sat_f64_u(f)
	e = u + X
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(as)
	br = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ap)
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = at
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aX
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aW
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(W)
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	if Y != 0 {
		goto F
	}
	bs = Fn3774(m, 86728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bs)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cx
	Fn2020(m, b+1168, b+528, 1053152, b+512)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
G:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cz
	l = b + 1008
	v = b + 496
	bu = m.G0
	d = bu - 48
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Z == 6 {
		goto H
	}
	if Z != 33 {
		goto I
	}
	bv = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*float64)(unsafe.Add(a, uint32(v)))
	w = aa + base.I32_trunc_sat_f64_u(do)
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw == bv {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bx != 0 {
		goto K
	}
J:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = av
d:
	ax = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	Fn1891(m, l, d)
	a = m.M
l:
	m.G0 = d + 48
	az = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(az+-1) {
		goto L
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto m
	}
n:
	Fn3694(m, 42, 86776)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658498825491578880
	goto b
w:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b3
	Fn1896(m, b+1360, b+880)
	a = m.M
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4680518744861048832
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4673067354559610880
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4647925921678884864
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4680517645349421056
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4641803840935428096
	goto b
c:
	m.G0 = b + 3456
	return
e:
	dg = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	Fn3806(m, b+1392, b+160, 84560, 1091744)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn3806(m, b+1168, b+144, 84576, 1091816)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = E
	di = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	Fn2464(m, b+1168, b+128, b+112, b+96)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 0 {
		goto M
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto c
k:
	cS = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	Fn3806(m, b+1168, b+272, 86832, 1091384)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aN
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cU
	y = base.I32_wrap_i64(aN)
	if y != 33 {
		goto N
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	Fn1896(m, b+944, b+256)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	bO = Fn3786(m, b+240, 26712, 6)
	a = m.M
	I = base.F64_convert_i32_s(bO)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = I
	if base.F64_eq(I, float64(0)) != 0 {
		goto e
	}
	cZ = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c0
	Fn3806(m, b+1312, b+224, 86832, 1091456)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	Fn3806(m, b+1280, b+208, 86848, 1091528)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if ae != 33 {
		goto P
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	Fn1896(m, b+928, b+192)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	bR = Fn3786(m, b+176, 26696, 8)
	a = m.M
	a3 = base.F64_convert_i32_s(bR)
Q:
	if base.F64_eq(a3, float64(0)) != 0 {
		goto e
	}
	c7 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c8
	Fn3806(m, b+1168, b+80, 86832, 1091600)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn3806(m, b+1168, b+64, 86848, 1091672)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dq
	aO = 4680705112081956864
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	Fn2469(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bV == 0 {
		goto R
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto c
x:
	if K == 6 {
		goto S
	}
	aV = float64(0)
T:
	G = aV
	goto y
S:
	aV = float64(1)
	goto T
z:
	H = base.F64_convert_i32_u(base.B2i32(2 < uint32(r&-5)) & base.B2i32(r&-129 != 67))
	goto A
f:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	T = 72
	U = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[12]))))
	t = S * 12
	p = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	if uint32(bn) <= uint32(p) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13]))) = p + U
	bo = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(p)>>4)))) = uint8(T)
	k = p
V:
	q = R + k
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	Fn3768(m, k, V, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(k)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cs
	Fn1657(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	u = R
	goto E
C:
	bl = Fn3696(m, P, O)
	a = m.M
	j = bl
	goto D
U:
	bp = Fn3696(m, U, T)
	a = m.M
	k = bp
	goto V
F:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Y)
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(dp))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[16]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bB)>>4) & 1)
	goto l
I:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto l
K:
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(aa+by)))
	if i == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aw
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn3675(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
m:
	Fn1511(m, b+1232, 4)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	Fn3806(m, b+1216, b+464, 376, 1091240)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cH
	Fn1786(m, b+1168, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674270112
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto g
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto W
	}
	aC = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aC) {
		goto X
	}
	aD = aC
Y:
	z = aD
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	Fn2513(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aH = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn1978(m, b+1168, b+368, -199021106)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	Fn3806(m, b+1168, b+352, 86808, 1091312)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn2464(m, b+960, b+336, b+320, b+304)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aL+-1) {
		goto Z
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto h
	}
	goto e
L:
	if az == 0 {
		goto n
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	bC = Fn3680(m, b+480)
	a = m.M
	if bC == 0 {
		goto n
	}
	goto m
g:
	z = aA<<43 | base.I64_extend_i32_u(X) | -2251799813685248
	goto o
W:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
aa:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ab:
	z = base.I64_extend_i32_u(ad) | -2212217395085312
	goto o
X:
	aD = 9221120237041090560
	goto Y
p:
	bF = 0
	ab = Fn3674(m, bF, 4)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ab + bG
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(f, float64(0))
	if uint64(aE) < 4294967296 {
		goto ac
	}
	ac = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ac
	ad = ab
	goto ab
ac:
	ac = 1
	goto ad
h:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM == 0 {
		goto ae
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto c
Z:
	if aL == 0 {
		goto h
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	bL = Fn3680(m, b+288)
	a = m.M
	if bL != 0 {
		goto e
	}
	goto h
ae:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
N:
	I = base.F64_convert_i32_u(base.B2i32(2 < uint32(y&-5)) & base.B2i32(y&-129 != 67))
	goto O
P:
	if ae == 6 {
		goto af
	}
	a2 = float64(0)
ag:
	a3 = a2
	goto Q
af:
	a2 = float64(1)
	goto ag
R:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto c
M:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto c
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, h, i, j, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, k, l, d, n, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var c, o, p, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, f, r int64
	var s, t, bj, bk, bl, bm, bn, bo, bp, bq, u, v, br, bs, w, x int64
	var bt, bu, y, z, bv, bw, A, B, bx, by, C, D, bz, bA, E, F int64
	var bB, bC, G, H, bD, bE, I, J, bF, bG, K, L, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, N, O, b7, b8, P, Q, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, R, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, S, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg int64
	var e, T, g, U, dh, di, dj, dk, dl, dm float64
	V = m.G0
	b = V - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+1648)) < 131073 {
		goto b
	}
	Fn1427(m, b+1648)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	c = 0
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
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto e
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	p = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o
	Fn1777(m, b+1600, b+1056, b+1040, -1554927784)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if bb == 1 {
		h = b + 1600
		goto f
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bd
	Fn1523(m, b+1280, b+1024)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = b + 1280
f:
	e = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
h:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(j & 1206910978)
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = q
	Fn1559(m, b+1632, b+1008, 48512, b+992, 1564280, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bi
	Fn3806(m, b+1280, b+976, 147936, 1564352)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = r
	if base.I32_wrap_i64(f) != 7 {
		goto c
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(dh) != 0 {
		goto c
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = t
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	Fn1559(m, b+1280, b+336, 148232, b+320, 1564424, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bq
	Fn1559(m, b+1584, b+304, 148216, b+288, 1564496, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = v
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn1559(m, b+1280, b+272, 146088, b+256, 1564568, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = x
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	Fn1559(m, b+1568, b+240, 148856, b+224, 1564640, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = z
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	Fn1559(m, b+1552, b+208, 159616, b+192, 1564712, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = B
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	Fn1559(m, b+1280, b+176, 149152, b+160, 1564784, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn1559(m, b+1536, b+144, 147224, b+128, 1564856, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = F
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn1559(m, b+1520, b+112, 159640, b+96, 1564928, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = H
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	Fn1559(m, b+1280, b+80, 147208, b+64, 1565000, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = J
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	Fn1559(m, b+1280, b+48, 159736, b+32, 1565072, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = L
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn1559(m, b+1504, b+16, 159760, b, 1565144, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	m.G0 = b + 3696
	return
a:
	return
j:
	Fn3694(m, 42, 85048)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3694(m, 42, 85048)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn3694(m, 42, 85048)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 85048)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 85048)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3694(m, 42, 85048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3694(m, 42, 85048)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3694(m, 42, 85048)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3694(m, 42, 85048)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3694(m, 42, 85048)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		i = 0
		goto t
	}
	T = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto u
	}
	U = g
v:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
t:
	j = i
	goto h
u:
	U = base.F64_add(g, T)
	goto v
c:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bM
	Fn3806(m, b+1584, b+960, 148232, 1565216)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if ap == 0 {
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bQ
	Fn1559(m, b+1280, b+944, 148232, b+928, 1565288, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bU
	Fn3806(m, b+1552, b+912, 148216, 1565360)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if as == 0 {
		goto r
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bY
	Fn1559(m, b+1280, b+896, 148216, b+880, 1565432, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	Fn3806(m, b+1520, b+864, 146088, 1565504)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if av == 0 {
		goto q
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	Fn1559(m, b+1280, b+848, 146088, b+832, 1565576, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = O
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
	Fn1559(m, b+1280, b+816, 148856, b+800, 1565648, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Q
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	Fn1559(m, b+1504, b+784, 148912, b+768, 1565720, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cc
	Fn3806(m, b+1488, b+752, 159616, 1565792)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto p
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	Fn1559(m, b+1280, b+736, 159616, b+720, 1565864, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ci
	Fn3806(m, b+1472, b+704, 149152, 1565936)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto o
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cm
	Fn1559(m, b+1280, b+688, 149152, b+672, 1566008, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	Fn3806(m, b+1456, b+656, 147224, 1566080)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto n
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cs
	Fn1559(m, b+1280, b+640, 147224, b+624, 1566152, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	Fn3806(m, b+1440, b+608, 86568, 1566224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto m
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	Fn1559(m, b+1280, b+592, 86568, b+576, 1566296, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cA
	Fn3806(m, b+1424, b+560, 159640, 1566368)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = R
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cB
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if base.I32_wrap_i64(R) != 7 {
		goto d
	}
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(di) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 0
w:
	if cC == 0 {
		goto l
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cW
	Fn1559(m, b+1280, b+464, 159640, b+448, 1566656, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cY
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c0
	Fn3806(m, b+1280, b+432, 159736, 1566728)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c2
	if aS == 0 {
		goto k
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c6
	Fn1559(m, b+1280, b+416, 159736, b+400, 1566800, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	Fn3806(m, b+1344, b+384, 159760, 1566872)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if aW == 0 {
		goto j
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = de
	Fn1559(m, b+1280, b+368, 159760, b+352, 1566944, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
d:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	Fn3806(m, b+1392, b+544, 148216, 1566440)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cG
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	Fn3806(m, b+1376, b+528, 159656, 1566512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	Fn3806(m, b+1360, b+512, 159672, 1566584)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cM
	k = 3
	Fn1511(m, b+1328, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	d = l + base.I32_trunc_sat_f64_u(dl)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = dk
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dj
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cK)
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dm
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cN)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	if n != 0 {
		goto x
	}
	aP = Fn3774(m, 216144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aP)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cQ
	Fn2020(m, b+1280, b+496, 1083536, b+480)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
y:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cS
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto y
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, j, c, ab, ac, e, ad, q, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var d, a5, a6, a7, k, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh int64
	var r, bi, bj, bk, s, bl, bm, bn, bo, bp, bq, t, u, br, bs, v int64
	var w, bt, bu, x, y, bv, bw, z, bx, by, bz, bA, A, B, bB, bC int64
	var bD, bE, C, bF, bG, bH, bI, bJ, bK, bL, bM, l, bN, bO, bP, bQ int64
	var bR, n, bS, bT, D, E, bU, bV, F, G, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, H, I, c0, c1 int64
	var c2, c3, c4, c5, g, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, J, dn, K, L, do, dp, N, O, dq, dr int64
	var ds, dt, P, Q, du, dv, dw, dx, dy, dz, dA, dB, dC, R, h, S float64
	var T, U, V, o, dD, i, W, p, X, dE, dF float64
	Y = m.G0
	b = Y - 3472
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+1408)) < 131073 {
		goto g
	}
	Fn1427(m, b+1408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a5
	Fn1511(m, b+3456, 2)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a6
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dt
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a7
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = k
	if 1 < uint64(k+-1) {
		goto n
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto c
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bg
	Fn2469(m, l0, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l3)))
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn1511(m, b+1392, 2)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	e = j + base.I32_trunc_sat_f64_u(dw)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bh)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dv
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ad)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if q != 0 {
		goto o
	}
	ae = Fn3774(m, 217088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(ae)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = r
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bk
	Fn2020(m, b+3456, b+1024, 1083680, b+1008)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1760)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	dx = *(*float64)(unsafe.Add(a, uint32(c)+1752))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dx
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bp
	Fn2472(m, b+1296, b+992, b+976)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if bq != 1 {
		goto q
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_eq(dy, float64(-1)) != 0 {
		goto r
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah == 0 {
		goto s
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = u
	br = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	Fn1559(m, b+1376, b+960, 103000, b+944, 1582568, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	Fn1559(m, b+1360, b+928, 103016, b+912, 1582640, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = y
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bv
	Fn1559(m, b+3456, b+896, 103040, b+880, 1582712, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
r:
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1776)))
	dz = *(*float64)(unsafe.Add(a, uint32(c)+1768))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bz
	Fn2472(m, b+1232, b+864, b+848)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if bA != 1 {
		goto t
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_eq(dA, float64(-1)) != 0 {
		goto u
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		goto v
	}
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = A
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = B
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	Fn1559(m, b+3456, b+832, 103064, b+816, 1582784, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bE
u:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1792)))
	dB = *(*float64)(unsafe.Add(a, uint32(c)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bH
	Fn2472(m, b+1200, b+800, b+784)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if bI != 1 {
		goto w
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_eq(dC, float64(-1)) != 0 {
		h = float64(0)
		goto x
	}
w:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
	ap = Fn3786(m, b+768, 213192, 7)
	a = m.M
	if ap != 0 {
		goto y
	}
	R = float64(1)
z:
	h = R
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = h
	S = float64(0)
	if base.F64_gt(h, S)|base.F64_lt(h, S) != 1 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	aq = Fn3786(m, b+752, 139280, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	if aq != 0 {
		goto B
	}
	T = float64(1)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = T
A:
	l = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = l
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bN
	if 1 < uint64(l+-1) {
		goto D
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto i
	}
j:
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	i = dD
E:
	n = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = i
	if 1 < uint64(n+-1) {
		goto F
	}
	W = float64(0)
	if base.F64_gt(i, W)|base.F64_lt(i, W) == 1 {
		goto k
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az == 0 {
		goto G
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	Fn1559(m, b+3456, b+624, 91560, b+608, 1583000, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	aB = Fn3786(m, b+592, 120928, 4)
	a = m.M
	if aB == 0 {
		goto H
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	Fn1559(m, b+3456, b+576, 102984, b+560, 1583072, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b9
H:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	aD = Fn3786(m, b+544, 151984, 1)
	a = m.M
	if aD == 0 {
		goto I
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	Fn1559(m, b+3456, b+528, 103000, b+512, 1583144, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ch
I:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cj
	aF = Fn3786(m, b+496, 101704, 6)
	a = m.M
	if aF == 0 {
		goto J
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	Fn1559(m, b+3456, b+480, 103016, b+464, 1583216, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cp
J:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	aH = Fn3786(m, b+448, 213480, 4)
	a = m.M
	if aH == 0 {
		goto K
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	Fn1559(m, b+3456, b+432, 103040, b+416, 1583288, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cx
K:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	aJ = Fn3786(m, b+400, 96528, 1)
	a = m.M
	if aJ == 0 {
		goto L
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cD
	Fn1559(m, b+3456, b+384, 103064, b+368, 1583360, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cF
L:
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	aL = Fn3786(m, b+352, 167456, 2)
	a = m.M
	if aL == 0 {
		goto M
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	Fn1559(m, b+3456, b+336, 103088, b+320, 1583432, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cN
M:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cP
	aN = Fn3786(m, b+304, 213432, 2)
	a = m.M
	if aN != 0 {
		goto N
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	aO = Fn3786(m, b+288, 213440, 2)
	a = m.M
	if aO == 0 {
		goto O
	}
N:
	cS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	Fn1559(m, b+3456, b+272, 103120, b+256, 1583504, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
O:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	aQ = Fn3786(m, b+240, 149736, 9)
	a = m.M
	if aQ != 0 {
		goto P
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	aR = Fn3786(m, b+224, 149728, 4)
	a = m.M
	if aR == 0 {
		goto Q
	}
P:
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = I
	c0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c0
	Fn1559(m, b+3456, b+208, 103144, b+192, 1583576, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c3
e:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW != 7 {
		goto l
	}
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dE) != 0 {
		goto l
	}
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	aX = Fn3786(m, b+112, 149736, 9)
	a = m.M
	if aX != 0 {
		goto f
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	aY = Fn3786(m, b+96, 149728, 4)
	a = m.M
	if aY != 0 {
		goto f
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dk
	aZ = Fn3786(m, b+80, 149896, 4)
	a = m.M
	if aZ != 0 {
		goto f
	}
l:
	dl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dm
	Fn3806(m, b+3456, b+32, 103168, 1583792)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = J
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dn
	if base.I32_wrap_i64(J) != 2 {
		goto b
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(dF) != 1 {
		goto b
	}
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = L
	do = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	Fn1559(m, b+3456, b+16, 103168, b, 1583864, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = b + 3472
	return
a:
	return
c:
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1744)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ba
	du = *(*float64)(unsafe.Add(a, uint32(c)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = du
	goto h
n:
	if k == 0 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a9
	ab = Fn3680(m, b+1104)
	a = m.M
	if ab != 0 {
		goto h
	}
	goto c
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto p
v:
	Fn3694(m, 42, 85048)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3694(m, 42, 85048)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	R = float64(0)
	goto z
B:
	T = float64(0)
	goto C
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bR
	as = Fn3786(m, b+720, 96528, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	if as != 0 {
		goto R
	}
	o = float64(1)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = o
	i = o
	goto E
D:
	if l == 0 {
		goto j
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bP
	ar = Fn3680(m, b+736)
	a = m.M
	if ar == 0 {
		goto j
	}
	goto i
R:
	o = float64(0)
	goto S
G:
	Fn3694(m, 42, 85048)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn3694(m, 42, 85048)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == 0 {
		goto T
	}
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = E
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	Fn1559(m, b+3456, b+688, 103088, b+672, 1582856, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = F
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = G
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	Fn1559(m, b+3456, b+656, 103120, b+640, 1582928, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
F:
	if n == 0 {
		goto d
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	av = Fn3680(m, b+704)
	a = m.M
	if av == 0 {
		goto d
	}
	goto k
Q:
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	Fn3806(m, b+3456, b+176, 103144, 1583648)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c6
	p = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = p
	if 1 < uint64(g+-1) {
		goto U
	}
	X = float64(0)
	if base.F64_gt(p, X)|base.F64_lt(p, X) == 1 {
		goto e
	}
m:
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
	Fn1559(m, b+3456, b+144, 103144, b+128, 1583720, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = de
	goto e
U:
	if g == 0 {
		goto m
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c8
	aU = Fn3680(m, b+160)
	a = m.M
	if aU != 0 {
		goto e
	}
	goto m
f:
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = O
	dq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dq
	Fn1559(m, b+3456, b+64, 103168, b+48, 1583936, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, b, a5, a6, a7, a8, a9, J, ba, bb, bc, K, bd, be, bf, r int32
	var bg, bh, bi, L, N, O, P, s, n, bj, bk, bl, j, o, Q, bm int32
	var R, S, T, U, t, p, bn, bo, bp, k, q, V, bq, u, W, X int32
	var e, br, Y, bs, bt, l, v, bu, d, Z, bv, aa, w, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, ab, bG, x, ac, ad, bH, bI, bJ, bK int32
	var bL, bM, bN, y, bO, bP, bQ, ae, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0 int32
	var c, af, b1, b2, b3, b4, b5, ag, ah, b6, b7, b8, b9, ca, cb, ai int64
	var aj, ak, al, am, an, ao, cc, cd, ce, cf, ap, cg, ch, ci, cj, ck int64
	var cl, cm, g, aq, cn, co, cp, cq, cr, h, ar, cs, ct, cu, as, at int64
	var au, cv, cw, cx, cy, cz, av, i, aw, ax, ay, az, cA, cB, cC, cD int64
	var cE, cF, cG, cH, aA, aB, aC, aD, aE, z, aF, aG, cI, cJ, aH, aI int64
	var aJ, aK, A, B, cK, cL, cM, cN, aL, cO, cP, cQ, cR, aM, cS, cT int64
	var aN, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var C, D, aO, aP, aQ, c9, da, db, dc, dd, de, df, aR, dg, dh, aS int64
	var aT, E, F, di, dj, dk, dl, dm, dn, aU int64
	var aV, G, H, aW, aX, f, do, dp, aY, aZ, a0, a1, I, a2, a3, dq float64
	a4 = m.G0
	b = a4 - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5-(b+1408)) < 131073 {
		goto i
	}
	Fn1427(m, b+1408)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	a7 = Fn1861(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(a7)
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
	Fn3806(m, b+1376, b+896, 86664, 1061936)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch J {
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
		goto j
	default:
	}
	if J == 195 {
		goto j
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4673071752606121984
b:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b5
	ba = Fn3786(m, b+864, 26712, 6)
	a = m.M
	if ba == 0 {
		goto k
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	ah = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	Fn1978(m, b+1344, b+848, -199021106)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b7
	Fn3806(m, b+1328, b+832, 86680, 1147688)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if K != 33 {
		goto x
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	Fn1896(m, b+1184, b+816)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	bd = Fn3786(m, b+800, 26696, 8)
	a = m.M
	G = base.F64_convert_i32_s(bd)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = G
	if base.F64_eq(G, float64(0)) != 0 {
		goto k
	}
	ai = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	Fn1978(m, b+1168, b+784, -199021106)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	Fn3806(m, b+1168, b+768, 86680, 1147760)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = am
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = base.I32_wrap_i64(ao)
	if r != 33 {
		goto z
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	Fn1896(m, b+1136, b+752)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
	bg = Fn3786(m, b+736, 26712, 6)
	a = m.M
	H = base.F64_convert_i32_s(bg)
A:
	ap = ao & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = H
	aW = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(H, float64(0)) != 0 {
		goto f
	}
	if ap != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto f
	}
B:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ch
	Fn3806(m, b+1168, b+720, 392, 1147832)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if ci&4294967167 != 67 {
		goto f
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ck
	Fn3806(m, b+1264, b+704, 392, 1147904)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	O = 72
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[12]))))
	s = N * 12
	n = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	if uint32(bj) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13]))) = n + P
	bk = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(n)>>4)))) = uint8(O)
	j = n
D:
	o = L + j
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cm
	Fn3768(m, j, Q, b+688)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(j)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	Fn1657(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = L
E:
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aX
	W = 4
	Fn1511(m, b+1248, W)
	a = m.M
	f = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	X = base.I32_trunc_sat_f64_u(f)
	e = u + X
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(as)
	br = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ap)
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = at
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = aX
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = aW
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(W)
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	if Y != 0 {
		goto F
	}
	bs = Fn3774(m, 140520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bs)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cx
	Fn2020(m, b+1168, b+528, 1062008, b+512)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
G:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cz
	l = b + 1008
	v = b + 496
	bu = m.G0
	d = bu - 48
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Z == 6 {
		goto H
	}
	if Z != 33 {
		goto I
	}
	bv = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*float64)(unsafe.Add(a, uint32(v)))
	w = aa + base.I32_trunc_sat_f64_u(do)
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw == bv {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bx != 0 {
		goto K
	}
J:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = av
d:
	ax = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	Fn1891(m, l, d)
	a = m.M
l:
	m.G0 = d + 48
	az = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(az+-1) {
		goto L
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto m
	}
n:
	Fn3694(m, 42, 86776)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658498825491578880
	goto b
w:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b3
	Fn1896(m, b+1360, b+880)
	a = m.M
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4680518744861048832
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4673067354559610880
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4647925921678884864
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4680517645349421056
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4641803840935428096
	goto b
c:
	m.G0 = b + 3456
	return
e:
	dg = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	Fn3806(m, b+1392, b+160, 84560, 1148480)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	Fn3806(m, b+1168, b+144, 84576, 1148552)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = E
	di = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	Fn2464(m, b+1168, b+128, b+112, b+96)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 0 {
		goto M
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto c
k:
	cS = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	Fn3806(m, b+1168, b+272, 86832, 1148120)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aN
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cU
	y = base.I32_wrap_i64(aN)
	if y != 33 {
		goto N
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	Fn1896(m, b+944, b+256)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	bO = Fn3786(m, b+240, 26712, 6)
	a = m.M
	I = base.F64_convert_i32_s(bO)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = I
	if base.F64_eq(I, float64(0)) != 0 {
		goto e
	}
	cZ = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c0
	Fn3806(m, b+1312, b+224, 86832, 1148192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	Fn3806(m, b+1280, b+208, 86848, 1148264)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if ae != 33 {
		goto P
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	Fn1896(m, b+928, b+192)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	bR = Fn3786(m, b+176, 26696, 8)
	a = m.M
	a3 = base.F64_convert_i32_s(bR)
Q:
	if base.F64_eq(a3, float64(0)) != 0 {
		goto e
	}
	c7 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c8
	Fn3806(m, b+1168, b+80, 86832, 1148336)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn3806(m, b+1168, b+64, 86848, 1148408)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dq
	aO = 4680705112081956864
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	Fn2469(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bV == 0 {
		goto R
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto c
x:
	if K == 6 {
		goto S
	}
	aV = float64(0)
T:
	G = aV
	goto y
S:
	aV = float64(1)
	goto T
z:
	H = base.F64_convert_i32_u(base.B2i32(2 < uint32(r&-5)) & base.B2i32(r&-129 != 67))
	goto A
f:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	T = 72
	U = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[12]))))
	t = S * 12
	p = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	if uint32(bn) <= uint32(p) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13]))) = p + U
	bo = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bo+int32(uint32(p)>>4)))) = uint8(T)
	k = p
V:
	q = R + k
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k + 16
	V = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	Fn3768(m, k, V, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(k)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cs
	Fn1657(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	u = R
	goto E
C:
	bl = Fn3696(m, P, O)
	a = m.M
	j = bl
	goto D
U:
	bp = Fn3696(m, U, T)
	a = m.M
	k = bp
	goto V
F:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(Y)
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(dp))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[16]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bB)>>4) & 1)
	goto l
I:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto l
K:
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(aa+by)))
	if i == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aw
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aw
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn3675(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
m:
	Fn1511(m, b+1232, 4)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	Fn3806(m, b+1216, b+464, 376, 1147976)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cH
	Fn1786(m, b+1168, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674270112
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto g
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto W
	}
	aC = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aC) {
		goto X
	}
	aD = aC
Y:
	z = aD
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	Fn2513(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aH = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn1978(m, b+1168, b+368, -199021106)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	Fn3806(m, b+1168, b+352, 86808, 1148048)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn2464(m, b+960, b+336, b+320, b+304)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aL+-1) {
		goto Z
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto h
	}
	goto e
L:
	if az == 0 {
		goto n
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	bC = Fn3680(m, b+480)
	a = m.M
	if bC == 0 {
		goto n
	}
	goto m
g:
	z = aA<<43 | base.I64_extend_i32_u(X) | -2251799813685248
	goto o
W:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
aa:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ab:
	z = base.I64_extend_i32_u(ad) | -2212217395085312
	goto o
X:
	aD = 9221120237041090560
	goto Y
p:
	bF = 0
	ab = Fn3674(m, bF, 4)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ab + bG
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(f, float64(0))
	if uint64(aE) < 4294967296 {
		goto ac
	}
	ac = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ac
	ad = ab
	goto ab
ac:
	ac = 1
	goto ad
h:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bM == 0 {
		goto ae
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto c
Z:
	if aL == 0 {
		goto h
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	bL = Fn3680(m, b+288)
	a = m.M
	if bL != 0 {
		goto e
	}
	goto h
ae:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
N:
	I = base.F64_convert_i32_u(base.B2i32(2 < uint32(y&-5)) & base.B2i32(y&-129 != 67))
	goto O
P:
	if ae == 6 {
		goto af
	}
	a2 = float64(0)
ag:
	a3 = a2
	goto Q
af:
	a2 = float64(1)
	goto ag
R:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto c
M:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto c
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, aC, aD, i, d, aE, aF, aG, aH, aI, aJ, F, p, G, s int32
	var aK, aL, aM, aN, aO, aP, t, aQ, aR, aS, aT, aU, aV, aW, H, x int32
	var y, u, aX, I, z, g, A, h, aY, aZ, a0, J, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, v, B, bb, bc, bd, be, n, bf, c, K int32
	var L, bg, C, bh, N, O, P, j, f, Q, R, D, bi, bj, bk, bl int32
	var bm, bn, bo, bp, S, w, bq, br, bs, bt, T int32
	var e, U, bu, bv, bw, V, bx, by, W, bz, bA, bB, X, bC, bD, bE int64
	var Y, bF, bG, bH, bI, Z, bJ, bK, bL, aa, bM, bN, bO, bP, k, ab int64
	var ac, bQ, bR, bS, bT, bU, bV, ad, bW, bX, bY, bZ, E, b0, b1, b2 int64
	var b3, b4, b5, ae, b6, b7, af, b8, b9, ca, cb, cc, cd, q, ag, ce int64
	var cf, cg, ah, l, ai, aj, ak, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, al, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, am, cR, cS int64
	var cT, an, ao, cU, cV, ap, aq, ar, cW, as, at, au, av, o, aw, ax float64
	var cX, cY, ay, r, cZ, c0, az, c1, c2, c3, c4, c5, aA float64
	_, _ = aM, aT
	aB = m.G0
	b = aB - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+832)) < 131073 {
		goto m
	}
	Fn1427(m, b+832)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	e = 0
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	d = i + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2704)))
	cT = *(*float64)(unsafe.Add(a, uint32(d)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bw
	Fn2471(m, b+720, b+624, b+608)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(V+-1) {
		goto w
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto n
	}
o:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2720)))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	Fn2471(m, b+704, b+544, b+528)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(Y+-1) {
		goto x
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto h
	}
y:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2720)))
	ar = *(*float64)(unsafe.Add(a, uint32(d)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn2471(m, b+768, b+496, b+480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	F = 0
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if aa != 7 {
		t = F
		goto i
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+768))
	p = base.I32_trunc_sat_f64_u(cW)
	G = i + p
	s = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if s == 0 {
		t = p
		goto i
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	aK = Fn1796(m, b+464)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		t = p
		goto i
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO+s*24)+22)))
	if aP == 0 {
		goto z
	}
	t = p
i:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	Fn1594(m, b+816, b+448)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aR = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(as))))
	at = as
	H = F
	x = t
	y = aR
	u = 65536
A:
	aX = *(*int32)(unsafe.Add(a, _consts[34]))
	if y == 0 {
		goto B
	}
	I = i + x
	z = i + base.I32_trunc_sat_f64_u(at)
	g = H + i + 9
	A = i
	h = 0
C:
	if u != 65536 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aY) <= uint32(h) {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(aZ) <= uint32(h) {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(A+a0)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bR
F:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if u == a3 {
		goto d
	}
	if aa != 7 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a4 == aX {
		goto d
	}
G:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	Fn1877(m, b+672, b+432, b+416)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ad+-1) {
		goto H
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+672))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto d
	}
b:
	T = h + 1
	if y != T {
		g = g + 12
		A = A + 8
		h = T
		goto C
	}
B:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
l:
	m.G0 = b + 2880
	return
a:
	return
n:
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2704)))
	cU = *(*float64)(unsafe.Add(a, uint32(d)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	Fn2471(m, l0, b+576, b+560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto l
w:
	if V == 0 {
		goto o
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	aF = Fn3680(m, b+592)
	a = m.M
	if aF == 0 {
		goto o
	}
	goto n
h:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	goto l
x:
	if Y == 0 {
		goto h
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	aI = Fn3680(m, b+512)
	a = m.M
	if aI != 0 {
		goto y
	}
	goto h
z:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV+s*24)+8))
	at = ar
	H = aW + 8
	x = p
	y = aS
	u = s
	goto A
j:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	goto k
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if a1&4 == 0 {
		goto b
	}
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ab == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	a2 = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a2)
	goto F
E:
	if k&4398046511104 != 0 {
		J = b + 688
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
d:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	E = *(*int64)(unsafe.Add(a, uint32(b)+808))
	o = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Fn3806(m, b+752, b+384, 84000, 1671560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	Fn2464(m, b+784, b+368, b+352, b+336)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(ae+-1) {
		goto I
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto b
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	cX = *(*float64)(unsafe.Add(a, uint32(d)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cX
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn1878(m, b+688, b+304, b+288)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cY, float64(0)) != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2704)))
	ay = *(*float64)(unsafe.Add(a, uint32(d)+2696))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = base.I64_extend_i32_u(v)
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if B == 72 {
		goto K
	}
	if B != 7 {
		goto L
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if x != base.I32_trunc_sat_f64_u(cZ) {
		goto c
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if u != bb {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if bc != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(E) != bd {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if be&1 != 0 {
		goto c
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	n = b + 736
	bf = m.G0
	c = bf - 48
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	c0 = *(*float64)(unsafe.Add(a, uint32(b+224)))
	L = K + base.I32_trunc_sat_f64_u(c0)
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	C = K + bg
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if bh != 0 {
		goto M
	}
	N = C + h*20
	az = *(*float64)(unsafe.Add(a, uint32(N)+8))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if q != 58 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	Fn3784(m, c+32, c)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = cf
p:
	m.G0 = c + 48
O:
	if cb != 1 {
		goto P
	}
	if v == 72 {
		goto Q
	}
	if v != 0 {
		goto R
	}
	Fn3694(m, 42, 85048)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ad == 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	a6 = Fn3680(m, b+400)
	a = m.M
	if a6 == 0 {
		goto b
	}
	goto d
I:
	if ae == 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	a9 = Fn3680(m, b+320)
	a = m.M
	if a9 == 0 {
		goto b
	}
	goto J
q:
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = c3
	goto O
e:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	al = cu
	goto q
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ct
	Fn2471(m, b+688, b+208, b+192)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto e
L:
	if B&-129 != 67 {
		goto c
	}
	if E != 1 {
		goto c
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	Fn1679(m, b+688, b+176, b+160)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto e
K:
	if E != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto r
	}
	j = base.I32_trunc_sat_f64_u(o)
S:
	if 2147483646 < uint32(j) {
		goto s
	}
	if base.F64_ne(o, base.F64_convert_i32_u(j)) != 0 {
		goto s
	}
	f = b + 688
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Q = base.I32_trunc_sat_f64_u(c2)
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	D = R + Q
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bi) <= uint32(j) {
		goto T
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(j) < uint32(bj) {
		goto U
	}
T:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
f:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(aj) != 0 {
		al = aj
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(Q)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	ch = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	Fn2157(m, b+688, b+240, j)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto e
M:
	O = h << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(C+h+O&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cg
	c1 = *(*float64)(unsafe.Add(a, uint32(C+O+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = c1
	goto p
N:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(n))) = az
	goto p
r:
	if base.F64_gt(o, float64(0)) != 0 {
		goto V
	}
	P = 0
W:
	j = P
	goto S
V:
	P = -1
	goto W
s:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn2471(m, b+688, b+272, b+256)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
U:
	bk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = *(*int64)(unsafe.Add(a, uint32(R+bk+j<<3)))
	if l == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
		*(*int64)(unsafe.Add(a, uint32(f))) = ai
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = l
		goto f
	}
	if l&4398046511104 != 0 {
		Fn3675(m, f, l)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
X:
	Fn3694(m, 42, 85048)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*float64)(unsafe.Add(a, uint32(l0))) = aA
	goto l
g:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	am = cQ
	aA = c5
	goto t
P:
	if v == 0 {
		goto X
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	Fn1764(m, b+688, b+144, b+128, b+112)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto g
R:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG
	Fn1764(m, b+688, b+32, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
Q:
	if base.F64_gt(r, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto u
	}
	w = base.I32_trunc_sat_f64_u(r)
Y:
	if 2147483646 < uint32(w) {
		goto v
	}
	if base.F64_ne(r, base.F64_convert_i32_u(w)) != 0 {
		goto v
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	Fn3771(m, base.I32_trunc_sat_f64_u(ay), w, b+48)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	am = cx
	aA = c4
	goto t
u:
	if base.F64_gt(r, float64(0)) != 0 {
		goto Z
	}
	S = 0
aa:
	w = S
	goto Y
Z:
	S = -1
	goto aa
v:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	Fn1764(m, b+688, b+96, b+80, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1597(m *base.Module, l0 int32, l1 int32) {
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
	var cS, cT, cU, W, aT, cV, cW, cX, cY, cZ, I, c0, c1, aU, aV, z int32
	var c2, A, s, aW, t, c3, c4, c5, aX, c6, c7, X, aY, c8, c9, aZ int32
	var da, db, J, dc, dd, a0, a1, a2, a3, K, a4, Y, de, a5, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, L, Z, a6, dr, ds, dt, N, u, f, a7, aa, du, ab, a8 float64
	var ac, ad, g, ae, a9, dv, ba, bb, dw, v, af, bc, w, dx, dy, O float64
	var dz, dA, bd, be float64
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = d + base.I32_trunc_sat_f64_u(dp)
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
	ai = 4677326862605615104
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	Fn1887(m, b+896, b+608, b+592)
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
	dr = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dr) == 0) != 0 {
		goto g
	}
	if C != 33 {
		goto I
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	Fn1597(m, b+896, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	ds = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ds))
K:
	m.G0 = b + 912
	return
b:
	Fn3694(m, 42, 26296)
	a = m.M
	do = m.ExcPending
	if do != 0 {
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
	dq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	L = dq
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
	Fn3694(m, 42, 5040)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3694(m, 42, 64640)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3694(m, 42, 64712)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3694(m, 42, 64760)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn3694(m, 42, 64832)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3694(m, 42, 5040)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn3694(m, 42, 65048)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn3694(m, 42, 64968)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn3694(m, 42, 64888)
	a = m.M
	df = m.ExcPending
	if df != 0 {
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
	Fn2464(m, b+784, b+576, b+560, b+544)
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
	dt = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aC = base.I32_trunc_sat_f64_u(dt)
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
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[12]))))
	T = aL * 12
	G = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	cE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	if uint32(cE) <= uint32(G) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13]))) = G + aM
	cF = *(*int32)(unsafe.Add(a, _consts[15]))
	cG = 72
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(G)>>4)))) = uint8(cG)
	q = G
Y:
	cI = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aN + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aO = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aN+aO, int32(0), int32(32))
	am = 4679808460349505536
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
	Fn2095(m, b+896, b+528, b+512, b+496)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = base.I32_trunc_sat_f64_u(du)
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
	Fn1759(m, b+896, b+416, b+400)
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
	cQ = Fn2101(m, b+384)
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
	aS = Fn2102(m, b+368, b+352, b+336)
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
	Fn1591(m, b+880, b+320, b+304, b+288)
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
	Fn3779(m, b+896, q, b+272)
	a = m.M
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
	dv = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dv) == 0) != 0 {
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
	Fn1817(m, b+896, b+256)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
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
	dx = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dx) == 0) != 0 {
		goto i
	}
	if I != 33 {
		goto al
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	Fn1597(m, b+896, b+192)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	dy = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aU = base.I32_trunc_sat_f64_u(dy)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(d+q)))
	z = d + aU
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if c2 == 0 {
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
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(c3) <= uint32(t) {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(c4) <= uint32(t) {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+c5+t<<3)))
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
	Fn1779(m, b+720, b+144, b+128)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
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
	c8 = Fn2101(m, b+112)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(c8)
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
	aZ = Fn2102(m, b+96, b+80, b+64)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aZ == -1 {
		J = X
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(d+aY+aZ<<2)))
	J = base.B2i32(db != 0)
A:
	ax = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	cp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1777(m, b+896, b+48, b+32, 378559351)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	cr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	if base.I32_wrap_i64(az) != 2 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+728))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if dd|base.I32_trunc_sat_f64_u(dz) == 0 {
		goto n
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(dA) != 0 {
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
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(bd, base.F64_convert_i32_u(de)) != 0 {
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
	Fn1784(m, b+896, b+16, 3)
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
	cH = Fn3696(m, aM, 72)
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
	Fn1679(m, b+768, b+480, b+464)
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
	Fn1759(m, b+752, b+448, b+432)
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
	dw = *(*float64)(unsafe.Add(a, uint32(b)+880))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dw))+4)))
	v = base.F64_convert_i32_u(cZ & 1)
	goto e
ah:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	Fn1767(m, b+880, b+224)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cY != 7 {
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
	cW = Fn3680(m, b+240)
	a = m.M
	v = base.F64_convert_i32_u(base.B2i32(cW == 0))
	goto e
aj:
	bc = af
	goto ak
al:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	Fn1784(m, b+896, b+208, 3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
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
	Fn1759(m, b+896, b+176, b+160)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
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
func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aF = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	cn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	Fn1765(m, b+528, b+64, b+48)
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
	Fn1781(m, b+560, b+16, b)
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
	K = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1533(m, b+560, b+176)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1767(m, b+560, b+192)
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
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = base.I32_trunc_sat_f64_u(ef)
	bm = *(*int32)(unsafe.Add(a, uint32(bk+bl)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	ai = Fn1676(m, b+432)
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
	Fn3694(m, 42, 3320)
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
	aJ = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	cv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	Fn1765(m, b+528, b+256, b+240)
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
	Fn1992(m, b+560, b+208)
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
	Fn1523(m, b+560, b+80)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1506(m, b+544, b+32)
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
	Fn1506(m, b+544, b+224)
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
	aM = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	cH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	Fn1765(m, b+528, b+320, b+304)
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
	f = Fn1676(m, b+272)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1506(m, b+544, b+288)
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
	aX = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	dA = Fn3787(m, b+352, b+336)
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
	Fn1679(m, b+480, b+384, b+368)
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
	Fn1679(m, b+480, b+416, b+400)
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
	dJ = Fn3787(m, b+112, b+96)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dV = Fn3787(m, b+144, b+128)
	a = m.M
	if dV != 0 {
		h = aC
		goto e
	}
aT:
	ca = D + 1
	goto aQ
B:
	dM = Fn3683(m, F)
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
	dY = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = dY + 1
	ej = *(*float64)(unsafe.Add(a, uint32(b)+448))
	i = g + base.I32_trunc_sat_f64_u(ej)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cd&16 == dX {
		ce = cd
		goto aV
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = d0 + 1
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
func Fn1935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, K, y, bD, bE, bF, bG, bH, bI, af, ag, bJ, bK, bL, bM, ah int64
	var bN, bO, bP, bQ, bR, ai, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aj int64
	var b1, b2, b3, b4, b5, L, ak, al, b6, b7, b8, b9, ca, cb, cc, am int64
	var cd, ce, cf, an, ao, ap, cg, aq, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, cs, ct, ar, as, at, cu, cv, cw, au, cx, cy, cz, av int64
	var aw, cA, cB, cC, cD, cE, cF, cG, cH, ax, cI, cJ, cK, cL, cM, k int64
	var ay, az, aA, cN, cO, cP, cQ, aB, cR, cS, cT, cU, cV int64
	var cW, b, N, cX, cY, cZ, c0, j, aC, z, l, c1, c2, c3, c4, i int32
	var c5, h, aD, aE, aF, O, aG, aH, A, B, c6, c7, aI, aJ, aK, c8 int32
	var o, P, c9, da, aL, aM, Q, v, aN, aO, p, aP, aQ, n, aR, aS int32
	var aT, aU, aV, aW, aX, aY, C, db, aZ, dc, a0, a1, dd, a2, a3, de int32
	var df, dg, a4, dh, di, R, dj, dk, dl, S, dm, dn, a5, do, dp, dq int32
	var a6, a7, a8, a9, dr, ba, ds, bb, bc, dt, bd, be, du, dv, dw, bf int32
	var dx, dy, T, dz, dA, dB, U, dC, dD, bg, dE, dF, dG, bh, q, D int32
	var V, W, X, bi, bj, dH, dI, Y, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, E, Z, dY, dZ, d0, bk, d1, bl, d2 int32
	var d3, d4, e, d5, d6, r, aa, bm, bn, F, G, bo, c, d7, d8, d9 float64
	var s, ab, bp, bq, w, br, bs, ac, bt, f, x, g, ea, eb, ec, ed float64
	var t, u, H, bu, ee, bv, bw, I, bx, ef, by, bz, J, bA, eg, bB float64
	var bC, ad, ae float64
	d = 0
	cW = m.G0
	b = cW - 912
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
	d3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if K != 7 {
		goto A
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(d4) == 0 {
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
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = y
	bD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	Fn1909(m, b+704, b+688, b+672, b+656)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
C:
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	Fn1760(m, b+896, b+640)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	e = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cZ != 1 {
		goto D
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = d5
E:
	aa = float64(0)
	if base.F64_gt(r, aa)|base.F64_lt(r, aa) != 1 {
		G = aa
		goto m
	}
	if base.F64_eq(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = r
		goto F
	}
	bm = float64(0)
	bn = base.F64_trunc(r)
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = base.I32_trunc_sat_f64_u(d3)
	z = j + aC
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	d7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c1 = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(d7))))
	switch c1 {
	case 0:
		f = float64(0)
		goto n
	case 1:
		goto H
	default:
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c2 != 1 {
		goto I
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	s = d8
J:
	ab = float64(0)
	if base.F64_gt(s, ab)|base.F64_lt(s, ab) != 1 {
		w = ab
		goto h
	}
	if base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto K
	}
	w = s
h:
	br = base.F64_sub(e, c)
	bs = float64(0)
	if base.F64_lt(w, bs) != 0 {
		goto L
	}
	ac = w
M:
	if base.F64_gt(ac, br) != 0 {
		goto N
	}
	bt = ac
O:
	f = bt
n:
	x = base.F64_convert_i32_s(l)
	g = base.F64_sub(base.F64_add(e, x), f)
	if base.F64_gt(g, float64(9.007199254740991e+15)) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	bN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	Fn1541(m, b+800, b+592, b+576)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if base.F64_le(g, float64(2.147483647e+09)) == 0 {
		goto d
	}
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+872)))
	if bQ != 72 {
		goto d
	}
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	if bR != 72 {
		goto d
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = base.I32_trunc_sat_f64_u(ea)
	c5 = *(*int32)(unsafe.Add(a, uint32(j+i)+12))
	if c5 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	eb = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = base.I32_trunc_sat_f64_u(eb)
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
	ec = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = j + base.I32_trunc_sat_f64_u(ec)
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if c6 < A {
		goto d
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	Fn1772(m, b+896, b+560)
	a = m.M
	ed = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ne(ed, float64(0)) != 0 {
		goto T
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	Fn1793(m, b+896, b+544)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aK = base.I32_trunc_sat_f64_s(t)
U:
	if A <= O {
		v = 1
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	o = O
V:
	P = 0
	if uint32(c8) <= uint32(o) {
		v = P
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(c9) <= uint32(o) {
		v = P
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bW = *(*int64)(unsafe.Add(a, uint32(j+da+o<<3)))
	if bW == 0 {
		v = P
		goto f
	}
	aL = 1
	aM = o + aL
	if aM < o {
		goto W
	}
	Q = aM
X:
	if Q < A {
		o = Q
		goto V
	}
	v = aL
f:
	if v&aK == 0 {
		goto d
	}
T:
	if aD == 0 {
		goto Y
	}
	p = base.I32_trunc_sat_f64_s(c)
Z:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	n = base.I32_trunc_sat_f64_s(f)
aa:
	u = base.F64_sub(base.F64_sub(e, base.F64_convert_i32_s(p)), base.F64_convert_i32_s(n))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aT = base.I32_trunc_sat_f64_s(u)
ab:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aW = base.I32_trunc_sat_f64_s(g)
ac:
	aX = Fn3770(m, h, aW)
	a = m.M
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto ad
	}
	C = aY
ae:
	if n < 1 {
		goto b
	}
	db = Fn3770(m, i, n)
	a = m.M
	aZ = n << 3
	if aZ == 0 {
		goto af
	}
	base.MemoryCopy(m, j+db, j+C+p<<3, aZ)
af:
	if i == 0 {
		goto b
	}
	dc = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a0 == dc {
		goto b
	}
	a1 = int32(uint32(i) >> 4)
	if uint32(i) < uint32(a0) {
		goto ag
	}
	dd = *(*int32)(unsafe.Add(a, _consts[37]))
	a2 = int32(uint32(i) >> 5)
	a3 = dd + a2&134217472 + a2&224
	bX = *(*int64)(unsafe.Add(a, uint32(a3)))
	bY = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(a1))%64))&(bY^-1) == 0 {
		goto ah
	}
ag:
	de = *(*int32)(unsafe.Add(a, _consts[38]))
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(de+int32(uint32(i)>>9)))) = uint8(df)
ah:
	dg = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+a1))))
	if a4 == 72 {
		goto b
	}
	if a4 == 246 {
		goto b
	}
	dh = 72
	di = *(*int32)(unsafe.Add(a, _consts[39]))
	R = int32(uint32(i) >> 13)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+R))))
	switch dj + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
b:
	if l == n {
		goto t
	}
	a6 = aT << 3
	if a6 == 0 {
		goto t
	}
	a7 = j + C
	a8 = 3
	base.MemoryCopy(m, a7+(p+l)<<(uint(a8)%32), a7+(n+p)<<(uint(a8)%32), a6)
t:
	if l < 1 {
		goto u
	}
	a9 = 0
	dr = Fn3770(m, aC, a9)
	a = m.M
	ba = l << 3
	if ba == a9 {
		goto u
	}
	base.MemoryCopy(m, j+C+p<<3, j+dr, ba)
u:
	if h == 0 {
		goto c
	}
	ds = 0
	bb = *(*int32)(unsafe.Add(a, _consts[36]))
	if bb == ds {
		goto c
	}
	bc = int32(uint32(h) >> 4)
	if uint32(h) < uint32(bb) {
		goto ak
	}
	dt = *(*int32)(unsafe.Add(a, _consts[37]))
	bd = int32(uint32(h) >> 5)
	be = dt + bd&134217472 + bd&224
	bZ = *(*int64)(unsafe.Add(a, uint32(be)))
	b0 = *(*int64)(unsafe.Add(a, uint32(be)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(bc))%64))&(b0^-1) == 0 {
		goto al
	}
ak:
	du = *(*int32)(unsafe.Add(a, _consts[38]))
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(h)>>9)))) = uint8(dv)
al:
	dw = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(dw+bc))))
	if bf == 72 {
		goto c
	}
	if bf == 246 {
		goto c
	}
	dx = 72
	dy = *(*int32)(unsafe.Add(a, _consts[39]))
	T = int32(uint32(h) >> 13)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+T))))
	switch dz + -1 {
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
	q = base.I32_trunc_sat_f64_u(g)
ao:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	V = D + h
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(q) {
		Y = D
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(q) {
		Y = D
		goto w
	}
	if uint32(W) < uint32(X) {
		goto ap
	}
	bi = X
aq:
	bj = (bi - q) << 3
	if bj == 0 {
		goto ar
	}
	dH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, D+dH+q<<3, int32(0), bj)
ar:
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = dI
w:
	*(*int32)(unsafe.Add(a, uint32(Y+h))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
as:
	m.G0 = b + 912
	return
e:
	if l < 1 {
		goto at
	}
	E = 0
	Z = j
	ae = float64(0)
au:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(c, ae)
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(dY) <= uint32(E) {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(dZ) <= uint32(E) {
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(Z+d0)))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	cN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn1775(m, b+896, b+64, b+48, b+32)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bl = E + 1
	if l != bl {
		E = bl
		Z = Z + 8
		ae = base.F64_add(ae, float64(1))
		goto au
	}
at:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = g
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	cR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	cT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	Fn1926(m, b+896, b+16, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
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
	cI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	cK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	Fn1537(m, b+896, b+96, b+80)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if base.F64_gt(ad, g) != 0 {
		bC = ad
		goto aw
	}
	goto e
P:
	Fn3694(m, 42, 6424)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3694(m, 42, 4816)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bI
	goto C
a:
	return
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	Fn1514(m, b+896, b+624)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	r = d6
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
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	Fn1514(m, b+896, b+608)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = d9
	goto J
K:
	bp = float64(0)
	bq = base.F64_trunc(s)
	if base.F64_eq(bq, bp) != 0 {
		w = bp
		goto h
	}
	w = bq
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
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	Fn1761(m, b+896, b+528, b+512)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ee, float64(0)) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bu
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b5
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
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	Fn1762(m, b+736, b+496, b+480)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cc
	Fn1763(m, b+896, b+464, b+448, b+432)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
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
	cd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	Fn1926(m, b+896, b+416, b+400)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if base.F64_gt(f, x) == 0 {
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
	cg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	Fn1761(m, b+896, b+240, b+224)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(I, x)
	ef = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ef, float64(0)) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bx
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	ch = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	cj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	Fn1762(m, b+720, b+176, b+160)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	Fn1775(m, b+896, b+144, b+128, b+112)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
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
	if base.F64_lt(t, float64(0)) != 0 {
		goto aM
	}
	aI = 2147483647
aN:
	if base.F64_ne(t, t) != 0 {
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
	p = aO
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
	n = aQ
	goto aa
aU:
	aP = -2147483648
	goto aV
aW:
	aQ = 0
	goto aX
r:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aY
	}
	aR = 2147483647
aZ:
	if base.F64_ne(u, u) != 0 {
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
	dq = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dq+int32(uint32(i)>>4)))) = uint8(dh)
	goto b
aj:
	if i&8191 != 0 {
		goto b
	}
	goto y
ai:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[40]))
	S = dl + R*12
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if dm&8 == dk {
		a5 = R
		goto a6
	}
	dn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	a5 = dn
a6:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	dp = base.I32_rem_u_s(i-a5<<13, do)
	if dp == 0 {
		goto y
	}
	goto b
z:
	dG = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(h)>>4)))) = uint8(dx)
	goto c
an:
	if h&8191 != 0 {
		goto c
	}
	goto z
am:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[40]))
	U = dB + T*12
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if dC&8 == dA {
		bg = T
		goto a7
	}
	dD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bg = dD
a7:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	dF = base.I32_rem_u_s(h-bg<<13, dE)
	if dF == 0 {
		goto z
	}
	goto c
v:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a8
	}
	bh = 0
a9:
	q = bh
	goto ao
a8:
	bh = -1
	goto a9
ap:
	bi = W
	goto aq
aA:
	if base.F64_lt(f, x) == 0 {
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
	cu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cu
	Fn1761(m, b+896, b+384, b+368)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(base.F64_add(J, x), float64(-1))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	eg = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(eg, float64(0)) != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bA
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	cz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	Fn1762(m, b+896, b+320, b+304)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	cA = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn1775(m, b+896, b+288, b+272, b+256)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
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
	cq = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ct
	Fn1537(m, b+896, b+208, b+192)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aD
bb:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	Fn1537(m, b+896, b+352, b+336)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto bc
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ay
	goto j
av:
	if k&4398046511104 != 0 {
		bk = b + 896
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
}
func Fn2248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aX, b, aY, aZ, S, T, D, u, a0, a1, a2, a3, n, a4, U, v int32
	var V, a5, d, a6, a7, a8, a9, W, X, E, w, ba, bb, bc, bd, j int32
	var be, Y, x, Z, bf, bg, bh, bi, aa, ab, bj, bk, ac, ad, F, y int32
	var bl, bm, bn, o, z, ae, bo, bp, af, f, ag, G, bq, br, bs, ah int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, p, ai, g, aj, H int32
	var bE, bF, bG, ak, bH, bI, bJ, bK, A, bL, bM, al, B, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX int32
	var c, k, am, bY, bZ, b0, b1, an, ao, b2, b3, b4, b5, b6, b7, ap int64
	var b8, b9, I, aq, ca, cb, ar, cc, cd, as, ce, cf, cg, ch, ci, cj int64
	var ck, e, at, cl, cm, cn, au, av, co, cp, aw, h, cq, J, ax, cr int64
	var cs, K, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, ay, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, az, aA, C, aB, aC, aD, i, c1, L, aE, c2 int64
	var c3, N, c4, c5, c6, c7, c8, c9, O, da, db, dc, dd, de, df, P int64
	var dg, dh, di, dj, dk, dl, aF, aG, aH, aI, dm, dn, do, dp, aJ, aK int64
	var dq, dr, ds, dt, aL, aM, du, dv, dw, dx, dy, aN, dz, dA, dB, dC int64
	var dD, dE, dF, dG, aO, l, aP, aQ, aR, aS, dH, dI int64
	var dJ, dK, dL, q, dM, dN, r, dO, dP, aT, dQ, Q, aU, aV, dR, dS float64
	var s, dT, dU, aW, dV, R, dW, dX, t, dY float64
	_ = a6
	aX = m.G0
	b = aX - 5520
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+1392)) < 131073 {
		goto l
	}
	Fn1427(m, b+1392)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
l:
	c = 0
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[12]))))
	D = S * 12
	u = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	if uint32(a0) <= uint32(u) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13]))) = u + T
	a1 = *(*int32)(unsafe.Add(a, _consts[15]))
	a2 = 72
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(u)>>4)))) = uint8(a2)
	n = u
A:
	a4 = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	v = U + n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	V = n + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, U+V, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	a5 = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(n+d))) = a5
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	bY = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bY
	a6 = 8
	bZ = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k
	Fn2464(m, b+1376, b+944, b+928, b+912)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if an != 0 {
		goto B
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dJ) == 0 {
		goto m
	}
B:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ao
	if an&4294967167 == 67 {
		goto n
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b5
	Fn2271(m, b+1216, b+896, b+880)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if a9 != 0 {
		goto n
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(dK) == 0 {
		goto C
	}
n:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[12]))))
	E = W * 12
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	ba = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	if uint32(ba) <= uint32(w) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = w + X
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	bc = 72
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(w)>>4)))) = uint8(bc)
	j = w
E:
	be = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Y + j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	Z = j + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, Y+Z, int32(0), int32(32))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b7
	Fn3768(m, j, 0, b+832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(j)
	aq = ap
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bg = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dL))))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bg)
	ar = aq
G:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cd
	Fn2238(m, b+1328, b+816)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	ab = base.I32_wrap_i64(ar)
	q = float64(0)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = q
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = as
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if ce != as {
		goto I
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_lt(q, dM) != 0 {
		goto o
	}
m:
	m.G0 = b + 5520
	return
a:
	return
z:
	a3 = Fn3696(m, T, 72)
	a = m.M
	n = a3
	goto A
J:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cb
	Fn2465(m, b+1360, b+848)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ar = I
	goto G
C:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b9
	Fn2237(m, b+1344, b+864)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	if I != 72 {
		goto J
	}
	aq = I
	goto F
D:
	bd = Fn3696(m, X, 72)
	a = m.M
	j = bd
	goto E
e:
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aO
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aP
	aQ = 4690893599141789696
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	aS = 4679810659372761088
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	Fn1518(m, b+1120, b+512, b+496, b+480, b+464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dI
	Fn3692(m, b+448)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn3694(m, 42, 363568)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = q
	ac = 72
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[12]))))
	F = aa * 12
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	bl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	if uint32(bl) <= uint32(y) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13]))) = y + ad
	bm = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(bm+int32(uint32(y)>>4)))) = uint8(ac)
	o = y
M:
	z = d + o
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o + 16
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	Fn3768(m, o, ae, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	Fn1657(m, b+1312, b+752, b+736, b+720, b+704)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = av
	co = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	Fn1878(m, b+3472, b+688, b+672)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	if base.F64_eq(dN, float64(0)) != 0 {
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if ab != 72 {
		goto N
	}
	if aw != 1 {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(r)
O:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(r, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ag = base.I32_trunc_sat_f64_u(dO)
	G = d + ag
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bq) <= uint32(f) {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(br) <= uint32(f) {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bs+f<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto P
	}
	K = 1
	Q = base.F64_reinterpret_i64(h)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = Q
h:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if cL&4294967167 == 67 {
		goto i
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cN
	Fn2264(m, b+1136, b+544)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(ay+-1) {
		goto Q
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto i
	}
	goto e
I:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ci
	bj = Fn3800(m, b+800, b+784)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != -1 {
		goto m
	}
	goto o
L:
	bn = Fn3696(m, ad, ac)
	a = m.M
	o = bn
	goto M
f:
	q = base.F64_add(q, float64(1))
	goto H
g:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cI
	Fn2471(m, b+3472, b+624, b+608)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cK
	goto h
N:
	if ab&-129 != 67 {
		goto g
	}
	if aw != 1 {
		goto g
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	Fn1679(m, b+3472, b+656, b+640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cE
	goto h
p:
	if base.F64_gt(r, float64(0)) != 0 {
		goto R
	}
	af = 0
S:
	f = af
	goto O
R:
	af = -1
	goto S
q:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	Fn2471(m, b+3472, b+592, b+576)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cy
	goto h
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(ag)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	Fn2157(m, b+3472, b+560, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	K = cs
	Q = dQ
	goto r
P:
	if h&4398046511104 == 0 {
		goto T
	}
	ah = b + 3472
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	J = cq
	aT = dP
U:
	if base.I32_wrap_i64(J) != 0 {
		K = J
		Q = aT
		goto r
	}
	goto b
T:
	J = int64(uint64(h)>>43) & 255
	aT = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto U
i:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cT
	Fn2271(m, b+1296, b+432, b+416)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bA != 0 {
		goto V
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(dR) == 0 {
		goto W
	}
V:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cV
	Fn3806(m, b+3472, b+400, 401472, 1715840)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cW
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dS
X:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aA
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn2464(m, b+1264, b+368, b+352, b+336)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if p != 72 {
		goto Y
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if aD != 1 {
		P = aD
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(s)
Z:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(s, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aj = base.I32_trunc_sat_f64_u(dT)
	H = d + aj
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bE) <= uint32(g) {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bF) <= uint32(g) {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bG+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto aa
	}
	N = 1
	R = base.F64_reinterpret_i64(i)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = R
	A = 1
k:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if bL != 2 {
		goto ab
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(dW) == 1 {
		goto f
	}
ab:
	if A == 0 {
		goto ac
	}
	if p == 72 {
		goto ad
	}
	if p != 0 {
		goto ae
	}
	Fn3694(m, 42, 363568)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if ay == 0 {
		goto e
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cP
	by = Fn3680(m, b+528)
	a = m.M
	if by == 0 {
		goto e
	}
	goto i
W:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	Fn2266(m, b+3472, b+384)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c0
	goto X
j:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	Fn2471(m, b+3472, b+288, b+272)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dl
	A = base.B2i32(base.I32_wrap_i64(P) == 1)
	goto k
Y:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if p&-129 != 67 {
		P = O
		goto j
	}
	if O != 1 {
		P = O
		goto j
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dd
	Fn1679(m, b+3472, b+320, b+304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = df
	A = 1
	goto k
s:
	if base.F64_gt(s, float64(0)) != 0 {
		goto af
	}
	ai = 0
ag:
	g = ai
	goto Z
af:
	ai = -1
	goto ag
t:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	Fn2471(m, b+3472, b+256, b+240)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c9
	A = 1
	goto k
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aj)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c2
	Fn2157(m, b+3472, b+224, g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	N = c3
	R = dV
	goto u
aa:
	if i&4398046511104 == 0 {
		goto ah
	}
	ak = b + 3472
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	L = c1
	aW = dU
ai:
	if base.I32_wrap_i64(L) != 0 {
		N = L
		R = aW
		goto u
	}
	goto c
ah:
	L = int64(uint64(i)>>43) & 255
	aW = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ai
d:
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	dY = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 33030144 <= uint32(b+3472) {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bQ-(b+3472)) < 131073 {
		goto v
	}
	Fn1427(m, b+3472)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
v:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aN
	if dy != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	bS = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dY))))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(bS)
w:
	dB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	Fn2466(m, b+3440, b+32, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto f
ac:
	if p == 0 {
		goto K
	}
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aL
	aM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aM
	du = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	Fn1764(m, b+3472, b+208, b+192, b+176)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
ae:
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	aK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aK
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	Fn1764(m, b+3472, b+96, b+80, b+64)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto d
ad:
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	t = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto x
	}
	B = base.I32_trunc_sat_f64_u(t)
ak:
	if 2147483646 < uint32(B) {
		goto y
	}
	if base.F64_ne(t, base.F64_convert_i32_u(B)) != 0 {
		goto y
	}
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aF
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn3771(m, base.I32_trunc_sat_f64_u(dX), B, b+112)
	a = m.M
	goto d
x:
	if base.F64_gt(t, float64(0)) != 0 {
		goto al
	}
	al = 0
am:
	B = al
	goto ak
al:
	al = -1
	goto am
y:
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aH
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aI
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	Fn1764(m, b+3472, b+160, b+144, b+128)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
aj:
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dA
	Fn2465(m, b+3456, b+48)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn3757(m *base.Module) {
	a := m.M
	var b, c int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = c + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = b
	return
}
