package p38

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p37"
	"unsafe"
)

func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, s, j, n, az, c, t, aA, u, o, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, v int32
	var aR, aS, aT, aU, w, g, aV, aW, aX, aY, aZ, a0, a1, a2, x, y int32
	var z, p, k, a3, a4, a5, e, l, A, a6, q, a7, a8, a9, ba, bb int32
	var bc, bd int32
	var d, be, bf, B, bg, bh, bi, C, bj, D, f, E, F, G, H, bk int64
	var bl, bm, bn, bo, bp, bq, br, I, J, bs, bt, bu, bv, bw, bx, K int64
	var h, L, N, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, O, P, i int64
	var Q, R, S, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, r, bS, bT int64
	var bU, bV, bW, bX, bY, T, bZ, b0, U, b1, b2, V, W, X, Y, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, Z, aa, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, ab, ac, ad, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, ae, af, cO, cP, ag, ah, cQ, cR, ai, aj, ak int64
	var cS, cT, cU, cV, al, am, cW, an, ao, ap, cX, aq, ar, cY, as, at float64
	au = m.G0
	b = au - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+1392)) < 131073 {
		goto h
	}
	Fn1438(m, b+1392)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
h:
	d = 0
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
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bf
	Fn3828(m, b+1360, b+1000, 203336, 1525544)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = B
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bg
	if base.I32_wrap_i64(B) != 7 {
		goto i
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(cS) != 0 {
		goto i
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bi
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	s = ay + l1
	cT = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cT
	C = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	j = b + 1216
	n = b + 856
	az = m.G0
	c = az - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if t == 6 {
		goto q
	}
	if t != 33 {
		goto r
	}
	aA = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	cU = *(*float64)(unsafe.Add(a, uint32(n)))
	o = u + base.I32_trunc_sat_f64_u(cU)
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB == aA {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aC != 0 {
		goto t
	}
s:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
c:
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	Fn1902(m, j, c)
	a = m.M
j:
	m.G0 = c + 48
	H = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(H+-1) {
		goto u
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto k
	}
l:
	Fn3716(m, 42, 86776)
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
b:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	m.G0 = b + 3440
	return
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(l1)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1120)))
	cY = *(*float64)(unsafe.Add(a, uint32(g)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto n
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 != 32 {
		goto w
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn1910(m, b+1200, b+40, b+24, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
o:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cF
	goto m
f:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	y = 72
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	p = x * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(a3) <= uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = k + z
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(k)>>4)))) = uint8(y)
	e = k
y:
	l = w + e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cu
	Fn3790(m, e, A, b+264)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	Fn3790(m, e, 1, b+248)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	Fn3790(m, e, 2, b+232)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1032)) = base.F64_convert_i32_u(e)
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ac
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	Fn1787(m, b+1200, b+216, b+200, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cD
	goto o
z:
	Fn3716(m, 42, 85048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	Fn2494(m, b+1200, b+600, b+584)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bS
	if 1 < uint64(r+-1) {
		goto A
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto g
	}
	goto b
i:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bH
	Fn2492(m, b+1264, b+984, b+968)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if aQ == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	cV = *(*float64)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(cV))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[9]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aG)>>4) & 1)
	goto j
r:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto j
t:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(u+aD)))
	if f == 0 {
		E = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		Fn3697(m, c+32, f)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
k:
	Fn1522(m, b+1328, 4)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	Fn3828(m, b+1312, b+824, 376, 1525616)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	Fn1797(m, b+1200, b+808, b+792)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = -2251799813685248
	I = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = J
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = J
	Fn2524(m, b+1296, b+776, b+760, b+744, 0, b+1192)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if aL == 0 {
		goto z
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bx
	Fn1570(m, b+1280, b+728, 203336, b+712, 1525688, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = K
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	N = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	Fn2106(m, b+1264, b+696, b+680, b+664)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	Fn2495(m, b+1200, b+648, b+632, b+616)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
u:
	if H == 0 {
		goto l
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bl
	aH = Fn3702(m, b+840)
	a = m.M
	if aH == 0 {
		goto l
	}
	goto k
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	v = base.I32_trunc_sat_f64_u(cW)
	if v != 0 {
		goto C
	}
	an = float64(1)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = an
	if v != 0 {
		goto d
	}
	O = 4679808460349505536
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = P
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	Fn2106(m, b+1200, b+952, b+936, b+920)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = S
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bK
	Fn2495(m, b+1200, b+904, b+888, b+872)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bN
	goto d
C:
	an = float64(0)
	goto D
g:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	g = w + l1
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = 4607182418800017408
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	Fn2503(m, b+1200, b+552, b+536)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = T
	cX = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cX
	if T != 6 {
		goto E
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	Fn1938(m, b+1080, b+408)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	if 1 < uint64(U+-1) {
		goto F
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto p
	}
	goto f
A:
	if r == 0 {
		goto g
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	aU = Fn3702(m, b+568)
	a = m.M
	if aU != 0 {
		goto b
	}
	goto g
E:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cg
	Fn3828(m, b+1232, b+520, 86128, 1697624)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aa
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	Fn2518(m, b+1200, b+504, b+488, b+472, b+456, b+440, b+424)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cs
	goto m
p:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	Fn3828(m, b+1248, b+376, 86128, 1526192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	Fn2518(m, b+1200, b+360, b+344, b+328, b+312, b+296, b+280)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ce
	goto o
F:
	if U == 0 {
		goto f
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	aX = Fn3702(m, b+392)
	a = m.M
	if aX == 0 {
		goto f
	}
	goto p
x:
	a5 = Fn3718(m, z, y)
	a = m.M
	e = a5
	goto y
n:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	Fn251(m, b+1280, l1, b+152, b+136)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
v:
	if q&255 == 0 {
		goto e
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	a7 = Fn3702(m, b+168)
	a = m.M
	if a7 == 0 {
		goto e
	}
	goto n
w:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cP
	Fn3828(m, b+1200, b+120, 47120, 1697696)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn2480(m, b+1200, b+104, b+88, b+72, b+56)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ch, b, ci, cj, ck, r, cl, cm, cn, n, e, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, s, d, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, S, T, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, g, c9 int32
	var o, t, da, db, dc, dd, de, df, dg, U, dh, V, di, dj, dk, dl int32
	var W, k, u, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, X, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var c, Y, Z, dL, dM, dN, dO, aa, ab, dP, dQ, ac, dR, dS, dT, dU int64
	var dV, v, ad, ae, af, dW, dX, dY, dZ, w, d0, d1, d2, ag, d3, d4 int64
	var d5, x, d6, d7, d8, ah, ai, aj, d9, ea, eb, ec, ed, ak, ee, ef int64
	var eg, eh, ei, al, am, an, ej, ek, el, em, en, ao, ap, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, aq, ey, ez, ar, eA, eB, as, at, au int64
	var av, eC, eD, eE, eF, eG, eH, aw, ax, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, ay, eY, eZ, y, az, aA, aB int64
	var e0, e1, e2, e3, l, e4, e5, aC, e6, e7, e8, e9, h, fa, fb, aD int64
	var aE, aF, fc, fd, fe, ff, fg, aG, aH, aI, aJ, fh, fi, fj, fk, fl int64
	var fm, fn, fo, aK, aL, fp, fq, fr, fs, ft, fu, fv, fw, aM, fx, fy int64
	var aN, fz, fA, fB, fC, fD, fE, fF, fG, aO, fH, fI, aP, fJ, fK, aQ int64
	var aR, z, A, fL, fM, fN, fO, aS, aT, B, C, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, aU, aV, f0, f1, D, aW, E, F, f2, f3 int64
	var f4, f5, G, f6, f7, f8, aX, f9, ga, gb, gc, gd, ge, i, gf, gg int64
	var aY, aZ, a0, gh, gi, gj, gk, gl, a1, a2, a3, a4, gm, gn, a5, a6 int64
	var a7, gp, gq, gr, a8, a9, ba, bb, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, H, bc, gC, gD, gE, gF, gG, gH, I, J, bd, be, bf, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, K, gR, gS, gT, gU, L, gV, gW int64
	var gX, gY, gZ, N, O, bg, bh, bi, g0, g1, g2, g3, g4, g5, g6, bj int64
	var bk, P, Q, g7, g8, g9, ha, hb, hc, bl, bm, bn, bo, hd, he, hf int64
	var hg, hh, hi, bp, bq, hj, hk, br, bs, hl, hm, hn, ho, hp, hq, hr int64
	var hs, bt, bu, ht, hu, hv, hw, hx, hy, bv, bw, hz, hA, bx, hB, hC int64
	var hD, by, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, bz, bA, hU, hV, hW, hX, hY, hZ, bB, bC, h0, h1, bD, bE int64
	var bF, bG, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, bH, bI, ic, id int64
	var bJ, bK, ie, ig, ih, ii, bL int64
	var ij, ik, R, il, bM, bN, im, bO, bP, in, io, ip, f, iq, bQ, bR float64
	var bS, bT, ir, j, bU, is, it, p, bV, bW, iu, iv, iw, ix, bX, bY float64
	var iy, bZ, b0, b1, b2, iz, b3, b4, iA, iB, q, b5, b6, iC, iD, b7 float64
	var iE, b8, iF, b9, ca, iG, cb, cc, iH, cd, ce, iI, iJ, iK, cf, cg float64
	ch = m.G0
	b = ch - 5280
	m.G0 = b
	if 33030144 <= uint32(b+3216) {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ci-(b+3216)) < 131073 {
		goto s
	}
	Fn1438(m, b+3216)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
s:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Y
	Z = 4684408817000120320
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Z
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Z
	Fn2483(m, b+2912, b+2496, b+2480)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ij = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	r = base.B2i32(dN == 1) & base.F64_eq(ij, float64(0))
	if r != 1 {
		goto I
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	P = dO
J:
	if P == 0 {
		goto e
	}
	Q = P
K:
	iJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = base.I32_trunc_sat_f64_u(iJ)
	if Q != 7 {
		goto L
	}
	if W == 0 {
		goto e
	}
L:
	k = base.I32_wrap_i64(Q)
	if k == 2 {
		goto e
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g8
	u = 0
	dm = Fn3808(m, b+624, u, u)
	a = m.M
	if dm == u {
		goto M
	}
e:
	if r == 0 {
		goto N
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	Fn3828(m, b+3184, b+64, 150440, 1177784)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn2480(m, b+5264, b+48, b+32, b+16, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
b:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	m.G0 = b + 5280
	return
a:
	return
f:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ib
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bH
	bI = 4684427508697792512
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bI
	ic = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ic
	Fn1721(m, b+5264, b+320, b+304)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bK
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	Fn2477(m, b+3200, b+288, b+272, b+256)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto b
O:
	Fn3716(m, 42, 85048)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn3716(m, 42, 85048)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if r == 0 {
		goto Q
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hs
	Fn3828(m, b+3184, b+240, 150440, 1177928)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hy
	Fn2480(m, b+5264, b+224, b+208, b+192, b+176)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
I:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aa
	ab = 4684410741145468928
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ab
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aa
	Fn2483(m, b+2880, b+2464, b+2448)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = -4616189618054758400
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ac
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if dR != ac {
		goto R
	}
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.F64_gt(ik, float64(-1)) != 0 {
		goto t
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	d = s + l1
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aq
	iq = *(*float64)(unsafe.Add(a, uint32(d)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = iq
	if aq != 9 {
		goto T
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ez
	Fn1938(m, b+2800, b+2336)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(ar+-1) {
		goto U
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto u
	}
v:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eT
	Fn2010(m, b+5264, b+2240, b+2224)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eV
V:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eX
W:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(ay+-1) {
		goto X
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aO
	ix = *(*float64)(unsafe.Add(a, uint32(d)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ix
	if aO != 9 {
		goto Y
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fI
	Fn1938(m, b+2720, b+1728)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(aP+-1) {
		goto Z
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto y
	}
z:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fY
	Fn2010(m, b+5264, b+1632, b+1616)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aa:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = iy
ab:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(aU+-1) {
		goto ac
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	b0 = float64(0)
	S = base.F64_gt(bZ, b0) | base.F64_lt(bZ, b0)
	if S != 0 {
		goto A
	}
	if S != 0 {
		goto ad
	}
	b1 = float64(1)
ae:
	i = 2
	q = b1
g:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	if 1 < uint64(i+-1) {
		goto af
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto h
	}
B:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gB
	g = s
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bc = H & 4294967295
	if bc == 1 {
		goto ag
	}
	b7 = float64(0)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = b7
	if bc != 1 {
		P = H
		goto J
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gD
	Fn2024(m, b+5264, b+896)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.F64_eq(iE, float64(0)) != 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	b8 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = b8
	o = g + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1936)))
	iF = *(*float64)(unsafe.Add(a, uint32(o)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = base.I64_extend_i32_u(t) & 255
	if 1 < uint32((t+-1)&255) {
		goto aj
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		goto i
	}
c:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bj
	Q = H
	goto K
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	R = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = R
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	e = n + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1856)))
	il = *(*float64)(unsafe.Add(a, uint32(e)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ad
	Fn3828(m, b+3136, b+1248, 84000, 1675448)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = af
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dZ
	Fn2475(m, b+3168, b+1232, b+1216, b+1200)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = w
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d0
	if 1 < uint64(w+-1) {
		goto ak
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto C
	}
j:
	x = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = x
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d6
	if 1 < uint64(x+-1) {
		goto al
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto k
	}
	g = n
	goto d
R:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dV
	cm = Fn3822(m, b+2432, b+2416)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != -1 {
		goto S
	}
	goto t
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = R
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1856)))
	im = *(*float64)(unsafe.Add(a, uint32(e)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ag
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d5
	Fn2482(m, b+3152, b+1168, b+1152)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto j
ak:
	if w == 0 {
		goto j
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d2
	cq = Fn3702(m, b+1184)
	a = m.M
	if cq == 0 {
		goto j
	}
	goto C
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = R
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1856)))
	in = *(*float64)(unsafe.Add(a, uint32(e)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = in
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ea
	Fn2477(m, b+5264, b+1120, b+1104, b+1088)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ed
	Fn3828(m, b+5264, b+1072, 84560, 1176920)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = io
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ak
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ee
	Fn3828(m, b+3072, b+1056, 84576, 1176992)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ei
	al = 4684412940168724480
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = am
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = an
	ip = *(*float64)(unsafe.Add(a, uint32(e)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ip
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	Fn2497(m, b+3008, b+1040, b+1024, b+1008)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = en
	Fn448(m, b+2992, l1, b+992)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ao
	ap = 4684411016023375872
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ev
	Fn3655(m, b+5264, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ex
	g = n
	goto d
al:
	if x == 0 {
		goto k
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d8
	cs = Fn3702(m, b+1136)
	a = m.M
	if cs != 0 {
		g = n
		goto d
	}
	goto k
T:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aw
	Fn3828(m, b+3040, b+2400, 134320, 1675520)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eN
	Fn2475(m, b+5264, b+2384, b+2368, b+2352)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eP
	goto W
u:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = as
	Fn3828(m, b+3120, b+2304, 134320, 1177064)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = au
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eF
	Fn2475(m, b+5264, b+2288, b+2272, b+2256)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eH
	goto V
U:
	if ar == 0 {
		goto v
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eB
	cz = Fn3702(m, b+2320)
	a = m.M
	if cz == 0 {
		goto v
	}
	goto u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1856)))
	ir = *(*float64)(unsafe.Add(a, uint32(d)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = az
	Fn3828(m, b+5264, b+2192, 84000, 1675592)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aA
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e3
	Fn2475(m, b+3104, b+2176, b+2160, b+2144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	l = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = j
	if 1 < uint64(l+-1) {
		goto am
	}
	bU = float64(0)
	if base.F64_gt(j, bU)|base.F64_lt(j, bU) == 1 {
		goto D
	}
	h = l
	p = j
l:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = h
	if 1 < uint64(h+-1) {
		goto an
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		goto m
	}
E:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fG
	g = s
	goto d
X:
	if ay == 0 {
		goto x
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eZ
	cF = Fn3702(m, b+2208)
	a = m.M
	if cF == 0 {
		goto x
	}
	goto w
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = f
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1856)))
	is = *(*float64)(unsafe.Add(a, uint32(d)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aC
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e8
	Fn2482(m, b+5264, b+2112, b+2096)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	it = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	h = e9
	p = it
	goto l
am:
	if l == 0 {
		h = 0
		p = j
		goto l
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e5
	cI = Fn3702(m, b+2128)
	a = m.M
	if cI == 0 {
		h = l
		p = j
		goto l
	}
	goto D
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = f
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1856)))
	iu = *(*float64)(unsafe.Add(a, uint32(d)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = iu
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aE
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aD
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fd
	Fn2477(m, b+5264, b+2064, b+2048, b+2032)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ff
	fg = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fg
	Fn3828(m, b+5264, b+2016, 84560, 1177136)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aG
	Fn3828(m, b+3024, b+2000, 84576, 1177208)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aJ
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fm
	Fn2511(m, b+2976, b+1984, b+1968)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fo
	Fn2490(m, b+2960, b+1952)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aK
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aL
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aK
	Fn2481(m, b+2944, b+1936, b+1920)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if fr != 1 {
		goto F
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if fs != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(iv, iw)
ao:
	aM = 4684413215046631424
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aM
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fy
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aM
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aN
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fE
	Fn3655(m, b+3088, b+1872, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto E
an:
	if h == 0 {
		goto m
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fb
	cK = Fn3702(m, b+2080)
	a = m.M
	if cK != 0 {
		goto E
	}
	goto m
F:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fw
	Fn1985(m, b+2928, b+1904, b+1888)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ao
Y:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aS
	Fn3828(m, b+5264, b+1792, 134320, 1675664)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = B
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = B
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fS
	Fn2475(m, b+5264, b+1776, b+1760, b+1744)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fU
	goto ab
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aQ
	Fn3828(m, b+5264, b+1696, 134320, 1177280)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = z
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = z
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fO
	Fn2475(m, b+5264, b+1680, b+1664, b+1648)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto aa
Z:
	if aP == 0 {
		goto z
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fK
	cT = Fn3702(m, b+1712)
	a = m.M
	if cT == 0 {
		goto z
	}
	goto y
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = f
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	iz = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	Fn3828(m, b+5264, b+1584, 84000, 1675736)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = F
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = E
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f5
	Fn2475(m, b+3056, b+1568, b+1552, b+1536)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = G
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = f6
	if 1 < uint64(G+-1) {
		goto ap
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto G
	}
n:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	i = ge
	q = iB
	goto g
ac:
	aV = 2
	if base.B2i32(aU == 0) == 0 {
		goto aq
	}
	i = aV
	q = float64(1)
	goto g
ad:
	b1 = float64(0)
	goto ae
aq:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f1
	T = Fn3702(m, b+1600)
	a = m.M
	if T != 0 {
		goto A
	}
	if T != 0 {
		goto ar
	}
	b2 = float64(1)
as:
	i = aV
	q = b2
	goto g
ar:
	b2 = float64(0)
	goto as
G:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	iA = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aX
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gb
	Fn2482(m, b+5264, b+1504, b+1488)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gd
	goto n
ap:
	if G == 0 {
		goto n
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f8
	c1 = Fn3702(m, b+1520)
	a = m.M
	if c1 == 0 {
		goto n
	}
	goto G
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = f
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	iC = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = iC
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aZ
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gi
	Fn2477(m, b+5264, b+1456, b+1440, b+1424)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gk
	gl = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gl
	Fn3828(m, b+5264, b+1408, 84560, 1177352)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a1
	Fn3828(m, b+5264, b+1392, 84576, 1177424)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = a4
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gn
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1904)))
	iD = *(*float64)(unsafe.Add(a, uint32(d)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a7
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a6
	Fn2497(m, b+5264, b+1376, b+1360, b+1344)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ba
	bb = 4684415688947793920
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bb
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a9
	Fn3655(m, b+5264, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gz
	goto B
af:
	if i == 0 {
		goto h
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gg
	c3 = Fn3702(m, b+1472)
	a = m.M
	if c3 != 0 {
		goto B
	}
	goto h
ag:
	b7 = float64(1)
	goto ah
ai:
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gQ
	Fn2023(m, b+5264, b+880)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = K
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gR
	if 1 < uint64(K+-1) {
		goto at
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		goto o
	}
H:
	L = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = L
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gV
	if 1 < uint64(L+-1) {
		goto au
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		goto p
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = b8
	db = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+1936)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(o)+1928)) = 4607182418800017408
	gG = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gG
	gH = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gH
	Fn3828(m, b+5264, b+720, 84560, 1177496)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	Fn3828(m, b+5264, b+704, 84576, 1177568)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = iG
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bd
	be = 4684418437726863360
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bd
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gM
	Fn2480(m, b+5264, b+688, b+672, b+656, b+640)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gO
	goto c
aj:
	if t&255 == 0 {
		goto i
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gF
	da = Fn3702(m, b+736)
	a = m.M
	if da != 0 {
		goto c
	}
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(l1)
	U = g + l1
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gU
	iH = *(*float64)(unsafe.Add(a, uint32(U)+1944))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = iH
	goto H
at:
	if K == 0 {
		goto o
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gT
	dg = Fn3702(m, b+864)
	a = m.M
	if dg != 0 {
		goto H
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(l1)
	V = g + l1
	di = 2
	*(*uint8)(unsafe.Add(a, uint32(V)+1952)) = uint8(di)
	*(*int64)(unsafe.Add(a, uint32(V)+1944)) = 4607182418800017408
	gY = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gY
	gZ = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gZ
	Fn3828(m, b+5264, b+832, 84560, 1177640)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	Fn3828(m, b+5264, b+816, 84576, 1177712)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = iI
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bg
	bh = 4684420636750118912
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g4
	Fn2480(m, b+5264, b+800, b+784, b+768, b+752)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g6
	goto c
au:
	if L == 0 {
		goto p
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gX
	dh = Fn3702(m, b+848)
	a = m.M
	if dh != 0 {
		goto c
	}
	goto p
N:
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hi
	dp = Fn3808(m, b+160, 150456, 5)
	a = m.M
	if dp == 0 {
		goto av
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dq == 0 {
		goto P
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bq
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn1570(m, b+3184, b+144, 150472, b+128, 1177856, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
av:
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bs
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn2477(m, b+3200, b+112, b+96, b+80)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
Q:
	if k != 1 {
		goto q
	}
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hA
	dv = Fn3826(m, b+608, b+592)
	a = m.M
	if dv != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(l1)
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	X = dw + l1
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(X)+1968)))
	iK = *(*float64)(unsafe.Add(a, uint32(X)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hD
	Fn2494(m, b+2560, b+576, b+560)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(by+-1) {
		goto aw
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto f
	}
q:
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hH
	dz = Fn3808(m, b+528, 150456, 5)
	a = m.M
	if dz == 0 {
		goto ax
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dA == 0 {
		goto O
	}
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hL
	Fn1570(m, b+5264, b+512, 150472, b+496, 1178000, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
aw:
	if by == 0 {
		goto f
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hF
	dy = Fn3702(m, b+544)
	a = m.M
	if dy == 0 {
		goto f
	}
	goto q
ax:
	hM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hP
	Fn429(m, b+5264, b, b+480, b+464)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hT
	if k < 6 {
		goto r
	}
	if base.B2i32(W == 0)&base.B2i32(k == 7) != 0 {
		goto r
	}
	if k|128 == 195 {
		goto r
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bz
	bA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bA
	hU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hU
	Fn1776(m, b+5264, b+448, b+432)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hX
ay:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h1
	Fn1721(m, b+5264, b+416, b+400)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	Fn2504(m, b+5264, b+384)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bG
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	Fn2477(m, b+3184, b+368, b+352, b+336)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
r:
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hZ
	goto ay
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cA, b, cB, cC, U, at, au, cD, cE, cF, av, h, z, aw, E, cG int32
	var cH, cI, cJ, cK, cL, F, cM, ax, cN, cO, cP, cQ, cR, cS, ay, V int32
	var az, G, W, cT, X, g, aA, Y, j, k, Z, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, w, db, f, aB int32
	var aC, dc, aa, dd, aD, aE, aF, t, aG, ab, de, df, dg, dh, di, dj int32
	var dk, aH, dl, aI, dm, dn, do, dp, dq, ac, dr, H, ds, dt, du, dv int32
	var dw, dx, dy, dz, ad, dA, dB, dC, dD, dE, dF, dG, l, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, ae, d1, d2, d3, af, d4, d5, d6, n, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, ag, eo, ep, eq, er int32
	var es, o, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, aJ, p, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, q, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, fg, fh, aK, aL, fi, r, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, s, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, aM int32
	var aN, fR, I, fS, fT, fU, fV, fW, ah, fX, aO, fY, fZ, f0, f1, f2 int32
	var f3 int32
	var c, J, f4, f5, f6, f7, f8, f9, aP, aQ, aR, aS, aT, aU, ga, gb int64
	var aV, aW, gc, aX, aY, gd, ge, gf, gg, d, u, aZ, a0, gh, gi, gj int64
	var gk, gl, gm, a1, gn, gp, gq, gr, gs, gt, gu, gv, a2, a3, gw, gx int64
	var gy, gz, a4, gA, gB, gC, gD, A, a5, gE, gF, gG, gH, v, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, a6, a7, g1, a8, g2, g3, g4, g5, g6, g7, i, ai, g8, g9, ha int64
	var hb, hc, aj, hd, he, hf, a9, hg, hh, ba, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, bb, ht, hu, bc, bd, hv, hw, hx, be, hy, hz int64
	var hA, hB, hC, hD, hE, hF, bf, bg, bh, hG, hH, hI, bi, bj, bk, bl int64
	var bm, bn, bo, hJ, hK, hL, hM, hN, hO, hP, bp, hQ, hR, bq, hS, hT int64
	var br, hU, hV, bs, bt, hW, hX, bu, hY, hZ, bv, bw, h0, h1, h2, h3 int64
	var h4, h5, bx, h6, h7, h8, h9, ia, ak, ib, ic, id, ie, by, ig, ih int64
	var ii, ij, K, L, ik, il, bz, bA, bB, im, in, io, bC, bD, bE, bF int64
	var bG, bH, bI, ip, bJ, iq, ir, is, it, iu, iv, bK, iw, bL, bM, ix int64
	var iy, iz, iA, iB, iC, bN, bO, iD, iE, bP, iF, iG, iH, iI, iJ, bQ int64
	var iK, bR, bS, iL, iM, iN, iO, iP, iQ, bT, bU, iR, iS, al, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, N, i7, i8, bV int64
	var i9, ja, bW, bX, jb, jc, bY, jd, je, bZ, b0, jf, jg, jh, ji, jj int64
	var jk, b1, jl, jm, jn, jo, jp, am, jq, jr, js, jt, ju, jv, jw, jx int64
	var jy, jz, O, jA, P, e, b2, Q, jB, jC, jD, jE, jF, jG, jH, jI int64
	var an, ao, b3, b4, jJ, jK, x, b5, b6, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, R, b7, jU, jV, jW, jX, jY, jZ, b8, j0, j1, j2, b9, j3 int64
	var j4, j5, j6, j7, j8, j9, ka, kb, ap, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, ca int64
	var kn, cb, ko, kp, B, cc, cd, ce, cf, kq, kr, ks, cg, kt, C, ku float64
	var D, ch, ci, cj, ck, cl, cm, kv, kw, kx, ky, kz, cn, co, kA, kB float64
	var kC, kD, kE, kF, kG, kH, kI, cp, S, aq, kJ, kK, kL, kM, kN, kO float64
	var kP, kQ, kR, cq, kS, kT, kU, kV, kW, cr, ar, cs, ct, cu, y, cv float64
	var T, cw, as, cx, kX, kY, cy, cz float64
	_, _, _ = cI, cP, ds
	cA = m.G0
	b = cA - 4848
	m.G0 = b
	if 33030144 <= uint32(b+2784) {
		goto C
	}
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cB-(b+2784)) < 131073 {
		goto C
	}
	Fn1438(m, b+2784)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
C:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J == c {
		goto k
	}
	if J != 7 {
		goto ac
	}
	kn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(kn) == 0 {
		goto k
	}
ac:
	U = base.I32_wrap_i64(J)
	if U != 33 {
		goto ad
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f5
	Fn1907(m, b+2336, b+1936)
	a = m.M
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f7
	at = Fn3808(m, b+1920, 26712, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 2
	if at != 0 {
		goto ae
	}
	cb = float64(1)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = cb
	if at == 0 {
		goto D
	}
k:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aV
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gc
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aX
	av = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = aX & 4294967295
	if aY != 7 {
		F = av
		goto l
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	z = base.I32_trunc_sat_f64_u(ko)
	aw = h + z
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+6)))
	if E == 0 {
		F = z
		goto l
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ge
	cG = Fn1807(m, b+1824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		F = z
		goto l
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*int32)(unsafe.Add(a, _consts[18]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cK+E*24)+22)))
	if cL == 0 {
		goto ag
	}
	F = z
l:
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gg
	Fn1605(m, b+2752, b+1808)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ax = base.I32_trunc_sat_f64_u(kp)
	cN = *(*int32)(unsafe.Add(a, uint32(h+ax)))
	ay = av
	V = F
	az = ax
	G = 65536
	W = cN
ah:
	cT = *(*int32)(unsafe.Add(a, _consts[19]))
	if W != 0 {
		goto ai
	}
	b2 = 195
	ar = float64(0)
aj:
	p = base.I32_trunc_sat_f64_u(ar)
	eJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if eJ != p {
		goto ak
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eK
ak:
	eL = *(*int32)(unsafe.Add(a, _consts[22]))
	if eL != p {
		goto al
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eM
al:
	eN = *(*int32)(unsafe.Add(a, _consts[24]))
	if eN != p {
		goto am
	}
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = eO
am:
	eP = *(*int32)(unsafe.Add(a, _consts[26]))
	if eP != p {
		goto an
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = eQ
an:
	eR = *(*int32)(unsafe.Add(a, _consts[28]))
	if eR != p {
		goto ao
	}
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = eS
ao:
	eT = *(*int32)(unsafe.Add(a, _consts[30]))
	if eT != p {
		goto ap
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = eU
ap:
	eV = *(*int32)(unsafe.Add(a, _consts[32]))
	if eV != p {
		goto aq
	}
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = eW
aq:
	eX = *(*int32)(unsafe.Add(a, _consts[34]))
	if eX != p {
		goto ar
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = eY
ar:
	Q = b2
	cs = ar
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Q
	if 1 < uint64(Q+-1) {
		goto at
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) != 1 {
		goto m
	}
E:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jI
	Fn3828(m, b+4832, b+304, 156944, 1648880)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ao
	b3 = 4681405500988850176
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jJ
	Fn2475(m, l3, b+288, b+272, b+256)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	b5 = x & -129
	if b5 != 67 {
		goto F
	}
	q = base.I32_trunc_sat_f64_u(y)
	e2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e2 != q {
		goto au
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = e3
au:
	e4 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e4 != q {
		goto av
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = e5
av:
	e6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e6 != q {
		goto aw
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = e7
aw:
	e8 = *(*int32)(unsafe.Add(a, _consts[26]))
	if e8 != q {
		goto ax
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = e9
ax:
	fa = *(*int32)(unsafe.Add(a, _consts[28]))
	if fa != q {
		goto ay
	}
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = fb
ay:
	fc = *(*int32)(unsafe.Add(a, _consts[30]))
	if fc != q {
		goto az
	}
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = fd
az:
	fe = *(*int32)(unsafe.Add(a, _consts[32]))
	if fe != q {
		goto aA
	}
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ff
aA:
	fg = *(*int32)(unsafe.Add(a, _consts[34]))
	if fg != q {
		goto F
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = fh
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = y
	cv = *(*float64)(unsafe.Add(a, uint32(l3)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b6 != 1 {
		goto aB
	}
	if x != 1 {
		goto e
	}
	if base.F64_ne(cv, y) != 0 {
		goto e
	}
d:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	m.G0 = b + 4848
	return
a:
	return
aC:
	Fn3716(m, 42, 85048)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	f8 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f9
	Fn3828(m, b+2768, b+1904, 84560, 1648736)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aP
	Fn3828(m, b+2736, b+1888, 84576, 1648808)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aR = 4684393973593145344
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aT
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gb
	Fn2475(m, b+4832, b+1872, b+1856, b+1840)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto d
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 2
	au = base.B2i32(uint32(U&-5) < 3) | base.B2i32(U&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(au)
	if au == 0 {
		goto k
	}
	goto D
ae:
	cb = float64(0)
	goto af
ag:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*int32)(unsafe.Add(a, _consts[18]))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ+cR+E*24)+8))
	ay = cS + 8
	V = z
	az = 0
	G = E
	W = cO
	goto ah
ai:
	X = h + az
	g = h + l1
	aA = h + V
	B = base.F64_convert_i32_u(l1)
	Y = base.I32_wrap_i64(J)
	j = ay + h + 9
	k = 0
	d = 195
	Z = h
aD:
	if G != 65536 {
		goto aE
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(cU) <= uint32(k) {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(cV) <= uint32(k) {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	u = *(*int64)(unsafe.Add(a, uint32(Z+cW)))
	if u == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(u) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = u
o:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gi
aG:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+6)))
	if G == cZ {
		goto f
	}
	if aY != 7 {
		goto aH
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c0 == cT {
		goto f
	}
aH:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gm
	Fn1888(m, b+2304, b+1792, b+1776)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(a1+-1) {
		goto aI
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto f
	}
	e = d
b:
	aJ = k + 1
	if W != aJ {
		j = j + 12
		k = aJ
		d = e
		Z = Z + 8
		goto aD
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if e&-129 != 67 {
		Q = e
		cs = cr
		goto as
	}
	b2 = e
	ar = cr
	goto aj
n:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a0
	goto o
aE:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if cX&4 == 0 {
		e = d
		goto b
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aZ == 5 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aZ
	cY = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(cY)
	goto aG
aF:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto o
f:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gv
	Fn3828(m, b+2624, b+1744, 84000, 1699640)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a3
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gw
	Fn2475(m, b+2720, b+1728, b+1712, b+1696)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(a4+-1) {
		goto aJ
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto G
	}
	e = d
	goto b
aI:
	if a1 == 0 {
		e = d
		goto b
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gp
	c2 = Fn3702(m, b+1760)
	a = m.M
	if c2 == 0 {
		e = d
		goto b
	}
	goto f
G:
	if Y == 72 {
		goto aK
	}
	if Y != 7 {
		goto aL
	}
	kq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if V != base.I32_trunc_sat_f64_u(kq) {
		goto c
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+6)))
	if G != c6 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if c7 != base.I32_trunc_sat_f64_u(kr) {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c8 != c9 {
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if da&1 != 0 {
		goto c
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gD
	w = b + 2640
	db = m.G0
	f = db - 48
	m.G0 = f
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	ks = *(*float64)(unsafe.Add(a, uint32(b+1616)))
	aC = aB + base.I32_trunc_sat_f64_u(ks)
	dc = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aa = aB + dc
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+6)))
	if dd != 0 {
		goto aM
	}
	aD = aa + k*20
	cg = *(*float64)(unsafe.Add(a, uint32(aD)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+17)))
	if A != 58 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(f))) = a5
	Fn3806(m, f+32, f)
	a = m.M
	gE = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = gF
H:
	m.G0 = f + 48
aO:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g7
	i = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = i
	D = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if i != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
I:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ai
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g8
	if 1 < uint64(ai+-1) {
		goto aQ
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto J
	}
p:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aj
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hd
	if 1 < uint64(aj+-1) {
		goto aR
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto K
	}
	e = d
	goto b
aJ:
	if a4 == 0 {
		e = d
		goto b
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gB
	c5 = Fn3702(m, b+1680)
	a = m.M
	if c5 == 0 {
		e = d
		goto b
	}
	goto G
g:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = g6
	goto aO
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a7
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = g1
	if base.I32_wrap_i64(a7) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aG)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a8
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g2
	Fn2168(m, b+2608, b+1632, t)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
aS:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g4
	goto g
q:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a6
	goto h
c:
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gY
	Fn2482(m, b+4832, b+1600, b+1584)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g0
	goto g
aL:
	if Y&-129 != 67 {
		goto c
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if gO != 1 {
		goto c
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gS
	Fn1690(m, b+4832, b+1568, b+1552)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gU
	goto g
aK:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if gH != 1 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto L
	}
	t = base.I32_trunc_sat_f64_u(C)
aT:
	if 2147483646 < uint32(t) {
		goto M
	}
	if base.F64_ne(C, base.F64_convert_i32_u(t)) != 0 {
		goto M
	}
	ku = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = base.I32_trunc_sat_f64_u(ku)
	ab = h + aG
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(de) <= uint32(t) {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(df) <= uint32(t) {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	v = *(*int64)(unsafe.Add(a, uint32(h+dg+t<<3)))
	if v == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(v) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = v
	goto h
aM:
	aE = k << 3
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(aa+k+aE&-64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gG
	kt = *(*float64)(unsafe.Add(a, uint32(aa+aE+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(w))) = kt
	goto H
aN:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(w))) = cg
	goto H
L:
	if base.F64_gt(C, float64(0)) != 0 {
		goto aV
	}
	aF = 0
aW:
	t = aF
	goto aT
aV:
	aF = -1
	goto aW
M:
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gL
	Fn2482(m, b+4832, b+1664, b+1648)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gN
	goto g
aU:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto h
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	aH = base.B2i32(i != 7) | base.B2i32(base.I32_trunc_sat_f64_u(D) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(aH)
	if aH != 1 {
		goto I
	}
	if base.I32_wrap_i64(i) != 2 {
		goto aX
	}
	ch = float64(0)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ch
	goto I
aX:
	ch = float64(1)
	goto aY
J:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hc
	aI = 0
	dm = Fn3808(m, b+1520, aI, aI)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	if dm != 0 {
		goto aZ
	}
	ck = float64(1)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = ck
	goto p
aQ:
	if ai == 0 {
		goto p
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ha
	dl = Fn3702(m, b+1536)
	a = m.M
	if dl == 0 {
		goto p
	}
	goto J
aZ:
	ck = float64(0)
	goto a0
K:
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a9
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hh
	ba = 4684408817000120320
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a9
	Fn2483(m, b+2272, b+1488, b+1472)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if hi != 1 {
		goto N
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.F64_ne(kv, float64(0)) != 0 {
		goto N
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hm
	Fn429(m, b+4832, b, b+1456, b+1440)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if hn != 1 {
		goto O
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if ho != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	kw = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_add(kw, kx)
r:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i8
a1:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bV
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ja
	bW = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bV
	Fn1721(m, b+2560, b+1360, b+1344)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ag = base.I32_wrap_i64(i)
	if ag < 6 {
		goto s
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(D) == 0)&base.B2i32(ag == 7) != 0 {
		goto s
	}
	if ag|128 == 195 {
		goto s
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bX
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jc
	bY = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bX
	Fn1776(m, b+2544, b+1328, b+1312)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
a2:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bZ
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bZ
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jg
	Fn1721(m, b+2528, b+1296, b+1280)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ji
	Fn2504(m, b+2512, b+1264)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if jj != 1 {
		goto P
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if jk != 1 {
		goto P
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b1
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_add(kS, kT)
	am = b1
a3:
	if d&4294967167 != 67 {
		goto a4
	}
	if am&4294967167 != 67 {
		goto t
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jt
	Fn3802(m, b+2480, b+1184, b+1168)
	a = m.M
Q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = O
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jA
	if O&-129 != 67 {
		P = O
		goto u
	}
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	o = base.I32_trunc_sat_f64_u(kW)
	et = *(*int32)(unsafe.Add(a, _consts[20]))
	if et != o {
		goto a5
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eu
a5:
	ev = *(*int32)(unsafe.Add(a, _consts[22]))
	if ev != o {
		goto a6
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ew
a6:
	ex = *(*int32)(unsafe.Add(a, _consts[24]))
	if ex != o {
		goto a7
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ey
a7:
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	if ez != o {
		goto a8
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = eA
a8:
	eB = *(*int32)(unsafe.Add(a, _consts[28]))
	if eB != o {
		goto a9
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = eC
a9:
	eD = *(*int32)(unsafe.Add(a, _consts[30]))
	if eD != o {
		goto ba
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = eE
ba:
	eF = *(*int32)(unsafe.Add(a, _consts[32]))
	if eF != o {
		goto bb
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = eG
bb:
	eH = *(*int32)(unsafe.Add(a, _consts[34]))
	if eH != o {
		goto bc
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = eI
bc:
	P = O
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4687074308063756288
	e = P
	goto b
aR:
	if aj == 0 {
		e = d
		goto b
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hf
	dn = Fn3702(m, b+1504)
	a = m.M
	if dn == 0 {
		e = d
		goto b
	}
	goto K
N:
	H = base.I32_wrap_i64(i)
	if H != 1 {
		goto i
	}
	ds = base.B2i32(i != 1)
	if i != 1 {
		goto bd
	}
	if base.F64_eq(D, float64(0)) != 0 {
		goto i
	}
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = B
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1968)))
	kz = *(*float64)(unsafe.Add(a, uint32(g)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bd
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hx
	Fn2494(m, b+2176, b+1152, b+1136)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(be+-1) {
		goto be
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto i
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = il
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = B
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	kJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bz
	bA = 4687073758307942400
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bB
	im = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bB
	io = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = io
	Fn2497(m, b+4832, b+688, b+672, b+656)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	Fn2491(m, b+4832, b+640)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = B
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	kK = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bG
	bH = 4687074033185849344
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	Fn2497(m, b+4832, b+624, b+608, b+592)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bJ
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if ir != 1 {
		goto S
	}
	if bJ != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_add(kL, kM)
v:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iC
bf:
	bN = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bN
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	Fn1721(m, b+4832, b+512, b+496)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bP
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iF
	if bP != 1 {
		goto T
	}
	if i != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(kO, D)
w:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iQ
bg:
	bT = 4684427508697792512
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bU
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	Fn1721(m, b+4832, b+416, b+400)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = al
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iT
	if d&4294967167 != 67 {
		goto bh
	}
	if al&4294967167 != 67 {
		goto x
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iX
	Fn3802(m, b+4832, b+352, b+336)
	a = m.M
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iZ
U:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	N = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = N
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if N&-129 != 67 {
		goto V
	}
	n = base.I32_trunc_sat_f64_u(cq)
	d7 = *(*int32)(unsafe.Add(a, _consts[20]))
	if d7 != n {
		goto bi
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = d8
bi:
	d9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d9 != n {
		goto bj
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ea
bj:
	eb = *(*int32)(unsafe.Add(a, _consts[24]))
	if eb != n {
		goto bk
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ec
bk:
	ed = *(*int32)(unsafe.Add(a, _consts[26]))
	if ed != n {
		goto bl
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ee
bl:
	ef = *(*int32)(unsafe.Add(a, _consts[28]))
	if ef != n {
		goto bm
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = eg
bm:
	eh = *(*int32)(unsafe.Add(a, _consts[30]))
	if eh != n {
		goto bn
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ei
bn:
	ej = *(*int32)(unsafe.Add(a, _consts[32]))
	if ej != n {
		goto bo
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ek
bo:
	el = *(*int32)(unsafe.Add(a, _consts[34]))
	if el != n {
		goto V
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = em
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cq
	P = N
	goto u
O:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hs
	Fn1985(m, b+2592, b+1424, b+1408)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if ac < 6 {
		goto r
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.B2i32(ac == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ky) == 0) != 0 {
		goto r
	}
	if ac|128 == 195 {
		goto r
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bb
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hu
	bc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bb
	Fn1776(m, b+2576, b+1392, b+1376)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a1
i:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hD
	Fn429(m, b+4832, b, b+1104, b+1088)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = B
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hF
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	kA = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bf
	bg = 4687073758307942400
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bh
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bf
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hI
	Fn2497(m, b+4832, b+1072, b+1056, b+1040)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	Fn2491(m, b+4832, b+1024)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = B
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))))
	kB = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = kB
	bn = 4687074033185849344
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bo
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hJ
	Fn2497(m, b+2464, b+1008, b+992, b+976)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if hK != 1 {
		goto W
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if hL != 1 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	kC = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	kD = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_add(kC, kD)
y:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hT
bp:
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = br
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hV
	bs = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = br
	Fn1721(m, b+2416, b+896, b+880)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if H < 6 {
		goto z
	}
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(D) == 0) != 0 {
		goto z
	}
	if H|128 == 195 {
		goto z
	}
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bt
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hX
	bu = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bt
	Fn1776(m, b+2400, b+864, b+848)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
bq:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bv
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h1
	Fn1721(m, b+2384, b+832, b+816)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h3
	Fn2504(m, b+2368, b+800)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if h4 != 1 {
		goto X
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if h5 != 1 {
		goto X
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bx
	kF = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(kF, kG)
	ak = bx
br:
	if d&4294967167 != 67 {
		goto bs
	}
	if ak&4294967167 != 67 {
		goto A
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ie
	Fn3802(m, b+4832, b+720, b+704)
	a = m.M
bt:
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	S = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = K
	if K&-129 != 67 {
		L = K
		aq = S
		goto Y
	}
	l = base.I32_trunc_sat_f64_u(S)
	dH = *(*int32)(unsafe.Add(a, _consts[20]))
	if dH != l {
		goto bu
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dI
bu:
	dJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if dJ != l {
		goto bv
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dK
bv:
	dL = *(*int32)(unsafe.Add(a, _consts[24]))
	if dL != l {
		goto bw
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dM
bw:
	dN = *(*int32)(unsafe.Add(a, _consts[26]))
	if dN != l {
		goto bx
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = dO
bx:
	dP = *(*int32)(unsafe.Add(a, _consts[28]))
	if dP != l {
		goto by
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dQ
by:
	dR = *(*int32)(unsafe.Add(a, _consts[30]))
	if dR != l {
		goto bz
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = dS
bz:
	dT = *(*int32)(unsafe.Add(a, _consts[32]))
	if dT != l {
		goto bA
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = dU
bA:
	dV = *(*int32)(unsafe.Add(a, _consts[34]))
	if dV != l {
		goto bB
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = dW
bB:
	L = K
	aq = S
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = aq
	P = L
	goto u
be:
	if be == 0 {
		goto R
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hz
	du = Fn3702(m, b+1120)
	a = m.M
	if du == 0 {
		goto R
	}
	goto i
W:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hP
	Fn1985(m, b+2448, b+960, b+944)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if ad < 6 {
		goto y
	}
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(ad == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kE) == 0) != 0 {
		goto y
	}
	if ad|128 == 195 {
		goto y
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bp
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hR
	bq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bp
	Fn1776(m, b+2432, b+928, b+912)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bp
z:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hZ
	goto bq
X:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h9
	Fn1985(m, b+2352, b+784, b+768)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	ak = ia
	goto br
A:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ij
	Fn1604(m, b+4832, b+752, b+736)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bt
bs:
	if d != 1 {
		goto A
	}
	if ak != 1 {
		goto A
	}
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = by
	kH = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cp = base.F64_add(kH, kI)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = cp
	L = by
	aq = cp
	goto Y
S:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iv
	Fn1985(m, b+4832, b+576, b+560)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bK
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iw
	ae = base.I32_wrap_i64(bK)
	if ae < 6 {
		goto v
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(ae == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kN) == 0) != 0 {
		goto v
	}
	if ae|128 == 195 {
		goto v
	}
	bL = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bM
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	Fn1776(m, b+4832, b+544, b+528)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iA
	goto bf
T:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iJ
	Fn1985(m, b+4832, b+480, b+464)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bQ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iK
	af = base.I32_wrap_i64(bQ)
	if af < 6 {
		goto w
	}
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.B2i32(af == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kP) == 0) != 0 {
		goto w
	}
	if af|128 == 195 {
		goto w
	}
	bR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bS
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	Fn1776(m, b+4832, b+448, b+432)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iO
	goto bg
x:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i3
	Fn1604(m, b+4832, b+384, b+368)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i5
	goto U
bh:
	if d != 1 {
		goto x
	}
	if al != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(kQ, kR)
	goto U
s:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = je
	goto a2
P:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jo
	Fn1985(m, b+2496, b+1248, b+1232)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	am = jp
	goto a3
t:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jx
	Fn1604(m, b+4832, b+1216, b+1200)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jz
	goto Q
a4:
	if d != 1 {
		goto t
	}
	if am != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_add(kU, kV)
	goto Q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 0
	goto E
at:
	if Q == 0 {
		goto m
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jC
	eZ = Fn3702(m, b+320)
	a = m.M
	if eZ != 0 {
		goto E
	}
	goto m
e:
	if b5 != 67 {
		goto Z
	}
	r = base.I32_trunc_sat_f64_u(y)
	fj = *(*int32)(unsafe.Add(a, _consts[20]))
	if fj != r {
		goto bC
	}
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fk
bC:
	fl = *(*int32)(unsafe.Add(a, _consts[22]))
	if fl != r {
		goto bD
	}
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fm
bD:
	fn = *(*int32)(unsafe.Add(a, _consts[24]))
	if fn != r {
		goto bE
	}
	fo = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = fo
bE:
	fp = *(*int32)(unsafe.Add(a, _consts[26]))
	if fp != r {
		goto bF
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = fq
bF:
	fr = *(*int32)(unsafe.Add(a, _consts[28]))
	if fr != r {
		goto bG
	}
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = fs
bG:
	ft = *(*int32)(unsafe.Add(a, _consts[30]))
	if ft != r {
		goto bH
	}
	fu = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = fu
bH:
	fv = *(*int32)(unsafe.Add(a, _consts[32]))
	if fv != r {
		goto bI
	}
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = fw
bI:
	fx = *(*int32)(unsafe.Add(a, _consts[34]))
	if fx != r {
		goto Z
	}
	fy = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = fy
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jP
	Fn459(m, b+2704, l1, b+208)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jR
	Fn459(m, b+4832, l1, b+192)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jT
	T = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if R&-129 != 67 {
		goto aa
	}
	s = base.I32_trunc_sat_f64_u(T)
	fB = *(*int32)(unsafe.Add(a, _consts[20]))
	if fB != s {
		goto bJ
	}
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fC
bJ:
	fD = *(*int32)(unsafe.Add(a, _consts[22]))
	if fD != s {
		goto bK
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fE
bK:
	fF = *(*int32)(unsafe.Add(a, _consts[24]))
	if fF != s {
		goto bL
	}
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = fG
bL:
	fH = *(*int32)(unsafe.Add(a, _consts[26]))
	if fH != s {
		goto bM
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = fI
bM:
	fJ = *(*int32)(unsafe.Add(a, _consts[28]))
	if fJ != s {
		goto bN
	}
	fK = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = fK
bN:
	fL = *(*int32)(unsafe.Add(a, _consts[30]))
	if fL != s {
		goto bO
	}
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = fM
bO:
	fN = *(*int32)(unsafe.Add(a, _consts[32]))
	if fN != s {
		goto bP
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = fO
bP:
	fP = *(*int32)(unsafe.Add(a, _consts[34]))
	if fP != s {
		goto aa
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = fQ
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = T
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b7 != 1 {
		goto bQ
	}
	I = base.B2i32(R == 1) & base.F64_eq(cw, T)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	as = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = as
	cx = float64(0)
	if base.F64_gt(as, cx)|base.F64_lt(as, cx) != 0 {
		goto bR
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fS != 72 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	fT = *(*int32)(unsafe.Add(a, _consts[1]))
	kX = *(*float64)(unsafe.Add(a, uint32(l3)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+base.I32_trunc_sat_f64_u(kX))))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(fU)
	ah = b + 2720
ab:
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b9
	kY = *(*float64)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_add(kY, float64(-1))
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	Fn2482(m, b+1952, b+112, b+96)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j7
	aO = Fn3808(m, b+80, 228008, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_s(aO)
	if aO == 0 {
		goto bT
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j9
	Fn456(m, b+2624, b+64)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
bT:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kb
bR:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ap
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kc
	if 1 < uint64(ap+-1) {
		goto bU
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto j
	}
	goto d
aB:
	aK = base.I32_wrap_i64(b6)
	aL = base.I32_wrap_i64(x)
	if aL&-129 != 67 {
		goto bV
	}
	if aK&-129 == 67 {
		goto bW
	}
bV:
	if aK != aL {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cv) != base.I32_trunc_sat_f64_u(y) {
		goto e
	}
	goto d
bW:
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jO
	fi = Fn3809(m, b+240, b+224)
	a = m.M
	if fi != 0 {
		goto d
	}
	goto e
bQ:
	aM = base.I32_wrap_i64(b7)
	aN = base.I32_wrap_i64(R)
	if aN&-129 != 67 {
		goto bX
	}
	if aM&-129 == 67 {
		jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = jU
		jV = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = jV
		jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = jW
		jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = jX
		fR = Fn3809(m, b+176, b+160)
		a = m.M
		I = fR
		goto B
	}
bX:
	if aM != aN {
		I = 0
		goto B
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(cw) == base.I32_trunc_sat_f64_u(T))
	goto B
bS:
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jZ
	Fn2476(m, b+4832, b+144)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b8
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = j0
	if b8 == 1 {
		ah = b + 2720
		goto ab
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j2
	Fn1534(m, b+4832, b+128)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	ah = b + 4832
	goto ab
j:
	kf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ki
	Fn453(m, b+2624, b, b+32)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if f1 == 0 {
		goto aC
	}
	kj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = km
	Fn1570(m, b+4832, b+16, 97048, b, 1648952, 1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto d
bU:
	if ap == 0 {
		goto j
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ke
	fZ = Fn3702(m, b+48)
	a = m.M
	if fZ != 0 {
		goto d
	}
	goto j
	goto j
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bi, en, b, bj, ay, bk, eo, ep, eq, ap, bl, er, es, bm, bn, et int32
	var eu, bo, az, aA, W, bp, ev, ew, bq, ex, br, ey, bs, bt, g, bu int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, bv, eI, aB, bw, bx, eJ, by int32
	var eK, aC, bz, bA, eL, bB, eM, aD, bC, bD, eN, bE, eO, aE, bF, bG int32
	var eP, bH, eQ, aF, bI, bJ, eR, eS, eT, bK, eU, aG, bL, bM, eV, bN int32
	var eW, aH, bO, bP, eX, bQ, eY, aI, bR, bS, eZ, bT, e0, aJ, bU, bV int32
	var e1, bW, e2, aK, bX, bY, e3, e4, e5, bZ, b0, b1, aL, aq, e6, e7 int32
	var e8, w, ar, b2, e9, fa, fb, b3, fc, aM, b4, b5, fd, b6, fe, aN int32
	var b7, b8, ff, b9, fg, aO, ca, cb, fh, cc, fi, aP, cd, ce, fj, cf int32
	var fk, aQ, cg, ch, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, ci, cj int32
	var aR, ck, cl, fv, aS, fw, fx int32
	var u, h, d, k, o, r, e, i, l, p, s, c, f, j, n, q int64
	var t, fy, fz, fA, fB, fC, as, fD, fE, fF, fG, cm, cn, fH, fI, co int64
	var fJ, fK, fL, fM, cp, cq, cr, cs, ct, cu, cv, N, aT, cw, cx, cy int64
	var cz, cA, cB, Q, aU, cC, cD, cE, cF, cG, cH, T, aV, cI, cJ, cK int64
	var cL, cM, cN, X, aW, cO, cP, cQ, cR, cS, cT, at, aX, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, cU, cV, cW, cX, cY, cZ, c0, O, aY, c1, c2 int64
	var c3, c4, c5, c6, R, aZ, c7, c8, c9, da, db, dc, U, a0, dd, de int64
	var df, dg, dh, di, Y, a1, dj, dk, dl, dm, dn, do, au, a2, fV, fW int64
	var fX, fY, fZ, f0, dp, dq, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int64
	var dr, ds, dt, gb, gc, gd, du, dv, dw, dx, dy, ge, gf, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var av, dz, dA, dB, dC, dD, dE, P, bd, dF, dG, dH, dI, dJ, dK, S int64
	var be, dL, dM, dN, dO, dP, dQ, V, bf, dR, dS, dT, dU, dV, dW, Z int64
	var bg, dX, dY, dZ, d0, d1, d2, aw, bh, gq, gr, gs, gt, gu, gv, gw int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, gx int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, gy int64
	var gz, gA, gB, v, ei, ej, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, ax, ek, el, em, x, y, z, A, B, C, D, E, F, G float64
	var gY, H, I, J, K, L, gZ, g0 float64
	_, _, _, _ = eu, ev, e4, fm
	bi = 0
	u = 0
	en = m.G0
	b = en - 3376
	m.G0 = b
	bj = -1
	h = u
	d = u
	k = u
	o = u
	r = u
	e = u
	i = u
	l = u
	p = u
	s = u
	c = u
	f = u
	j = u
	n = u
	q = u
	ay = bi
	bk = bi
af:
	if bj == 1 {
		g = ay
		bu = bk
		goto s
	}
	if 33030144 <= uint32(b+1184) {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eo-(b+1184)) < 131073 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = ay
	Fn1438(m, b+1184)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
t:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = eq
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 37
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = ap + l1
	gW = *(*float64)(unsafe.Add(a, uint32(bl)+920))
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fy
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = ap
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fA
	Fn468(m, b+1000, l1, b+568)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = 0
	bm = *(*int32)(unsafe.Add(a, _consts[42]))
	bn = bm + 1
	*(*int32)(unsafe.Add(a, _consts[42])) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = es
	et = *(*int32)(unsafe.Add(a, _consts[43]))
	if bm < et {
		br = bn
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = ap
	eu = 0
	bo = *(*int32)(unsafe.Add(a, _consts[42]))
	az = *(*int32)(unsafe.Add(a, _consts[43]))
	if bo <= az {
		bp = az
		goto ag
	}
	aA = az
ah:
	if aA != 0 {
		goto ai
	}
	W = 8
aj:
	if W < bo {
		aA = W
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = W
	bp = W
ag:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[44]))
	bq = Fn1434(m, ew, bp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = bq
	if bq != 0 {
		goto ak
	}
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	m.G0 = b + 3376
	return
a:
	fu = int32(m.ExcTag)
	gE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fu == 0 {
		goto am
	}
	m.ExcPending = 1
an:
	return
s:
	if bu != 0 {
		goto ao
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ez != 7 {
		goto ap
	}
	gX = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(gX) == 0 {
		goto b
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fC
	Fn3828(m, b+984, b+552, 88496, 1153520)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = ax
	as = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ax
	if 1 < uint64(as+-1) {
		goto aq
	}
	ek = float64(0)
	if base.F64_gt(ax, ek)|base.F64_lt(ax, ek) == 1 {
		goto w
	}
b:
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gp
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	H = *(*float64)(unsafe.Add(a, uint32(l4)))
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dA = dz + -1
	if 3 < uint64(dA) {
		goto c
	}
	switch base.I32_wrap_i64(dA) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ar
	}
	dB = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(dB) {
		goto as
	}
	dC = dB
at:
	P = r
	bd = dC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dG = dF + -1
	if 3 < uint64(dG) {
		goto d
	}
	switch base.I32_wrap_i64(dG) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto au
	}
	dH = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(dH) {
		goto av
	}
	dI = dH
aw:
	S = o
	be = dI
y:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	J = *(*float64)(unsafe.Add(a, uint32(l6)))
	dL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dM = dL + -1
	if 3 < uint64(dM) {
		goto e
	}
	switch base.I32_wrap_i64(dM) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ax
	}
	dN = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(dN) {
		goto ay
	}
	dO = dN
az:
	V = k
	bf = dO
z:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
	K = *(*float64)(unsafe.Add(a, uint32(l7)))
	dR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto f
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aA
	}
	dT = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(dT) {
		goto aB
	}
	dU = dT
aC:
	Z = h
	bg = dU
A:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bg
	L = *(*float64)(unsafe.Add(a, uint32(l8)))
	dX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dY = dX + -1
	if 3 < uint64(dY) {
		goto g
	}
	switch base.I32_wrap_i64(dY) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aD
	}
	dZ = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(dZ) {
		goto aE
	}
	d0 = dZ
aF:
	aw = d
	bh = d0
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gv
	Fn2524(m, b+776, b+152, b+136, b+120, 5, b+704)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = gZ
	gw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gw
	d3 = Z
	d4 = aw
	d5 = V
	d6 = S
	d7 = P
	d8 = e
	d9 = i
	ea = l
	eb = p
	ec = s
	ed = c
	ee = f
	ef = j
	eg = n
	eh = q
aG:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = fn + -1
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+1128)) = g0
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = 2
	aa = d3
	ab = d4
	ac = d5
	ad = d6
	ae = d7
	af = d8
	ag = d9
	ah = ea
	ai = eb
	aj = ec
	ak = ed
	al = ee
	am = ef
	an = eg
	ao = eh
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gz
	Fn468(m, b+672, l1, b+104)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+1148))
	if fp != 1 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gB
	Fn3714(m, b+8)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto v
u:
	ey = *(*int32)(unsafe.Add(a, _consts[44]))
	bs = ey + br*164 + -164
	bt = b + 588
	if bt == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	g = ap
	bu = 0
	goto s
ak:
	ex = *(*int32)(unsafe.Add(a, _consts[42]))
	br = ex
	goto u
ai:
	W = aA << 1
	goto aj
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gl
	Fn2475(m, b+792, b+200, b+184, b+168)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	gY = *(*float64)(unsafe.Add(a, uint32(b)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = gY
	gm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gm
	d3 = h
	d4 = d
	d5 = k
	d6 = o
	d7 = r
	d8 = a3
	d9 = a4
	ea = a5
	eb = a6
	ec = a7
	ed = a8
	ee = a9
	ef = ba
	eg = bb
	eh = bc
	goto aG
D:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gf
	a3 = e
	a4 = i
	a5 = l
	a6 = p
	a7 = s
	a8 = du
	a9 = dv
	ba = dw
	bb = dx
	bc = dy
	goto C
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	b0 = 72
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[5]))))
	aL = bZ * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[6])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	if uint32(e6) <= uint32(aq) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[6]))) = aq + b1
	e7 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(e7+int32(uint32(aq)>>4)))) = uint8(b0)
	w = aq
aL:
	ar = g + w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = w + 16
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f2
	Fn3790(m, w, b2, b+328)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f4
	Fn3790(m, w, 1, b+312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f6
	Fn3790(m, w, 2, b+296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f8
	Fn3790(m, w, 3, b+280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ga
	Fn3790(m, w, 4, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = 5
	dr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dr
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ds
	dt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+872)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dr
	gd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dt
	Fn1787(m, b+1048, b+248, b+232, b+216)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	du = c
	dv = f
	dw = j
	dx = n
	dy = q
	goto D
ao:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = e5 + -1
	dp = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dp
	dq = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = 1
	aa = h
	ab = d
	ac = k
	ad = o
	ae = r
	af = e
	ag = i
	ah = l
	ai = p
	aj = s
	ak = c
	al = f
	am = j
	an = n
	ao = q
	goto aH
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fG
	Fn3828(m, b+1112, b+520, 88496, 1153592)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	Fn3828(m, b+1080, b+504, 144600, 1153664)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eE != 6 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fI
	Fn1938(m, b+968, b+424)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	if 1 < uint64(co+-1) {
		goto aN
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+968))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto E
	}
	goto h
aq:
	if as == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fE
	eB = Fn3702(m, b+536)
	a = m.M
	if eB == 0 {
		goto b
	}
	goto w
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fU
	Fn3828(m, b+1016, b+488, 86128, 1673432)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = -2190227162529792
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cW = cV + -1
	if 3 < uint64(cW) {
		goto i
	}
	switch base.I32_wrap_i64(cW) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aO
	}
	cX = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(cX) {
		goto aP
	}
	cY = cX
aQ:
	O = s
	aY = cY
F:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	D = *(*float64)(unsafe.Add(a, uint32(l5)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	c2 = c1 + -1
	if 3 < uint64(c2) {
		goto j
	}
	switch base.I32_wrap_i64(c2) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aR
	}
	c3 = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(c3) {
		goto aS
	}
	c4 = c3
aT:
	R = p
	aZ = c4
G:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aZ
	E = *(*float64)(unsafe.Add(a, uint32(l6)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	c8 = c7 + -1
	if 3 < uint64(c8) {
		goto k
	}
	switch base.I32_wrap_i64(c8) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aU
	}
	c9 = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(c9) {
		goto aV
	}
	da = c9
aW:
	U = l
	a0 = da
H:
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a0
	F = *(*float64)(unsafe.Add(a, uint32(l7)))
	dd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto l
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aX
	}
	df = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(df) {
		goto aY
	}
	dg = df
aZ:
	Y = i
	a1 = dg
I:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a1
	G = *(*float64)(unsafe.Add(a, uint32(l8)))
	dj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dk = dj + -1
	if 3 < uint64(dk) {
		goto m
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a0
	}
	dl = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(dl) {
		goto a1
	}
	dm = dl
a2:
	au = e
	a2 = dm
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fX
	Fn2524(m, b+1064, b+472, b+456, b+440, 6, b+808)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	a3 = au
	a4 = Y
	a5 = U
	a6 = R
	a7 = O
	a8 = c
	a9 = f
	ba = j
	bb = n
	bc = q
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	Fn3828(m, b+1032, b+392, 86128, 1153736)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = -2190227162529792
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cr = cq + -1
	if 3 < uint64(cr) {
		goto n
	}
	switch base.I32_wrap_i64(cr) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto a3
	}
	cs = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(cs) {
		goto a4
	}
	ct = cs
a5:
	N = q
	aT = ct
K:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto o
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto a6
	}
	cy = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(cy) {
		goto a7
	}
	cz = cy
a8:
	Q = n
	aU = cz
L:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aU
	z = *(*float64)(unsafe.Add(a, uint32(l6)))
	cC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cD = cC + -1
	if 3 < uint64(cD) {
		goto p
	}
	switch base.I32_wrap_i64(cD) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto a9
	}
	cE = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(cE) {
		goto ba
	}
	cF = cE
bb:
	T = j
	aV = cF
M:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aV
	A = *(*float64)(unsafe.Add(a, uint32(l7)))
	cI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cJ = cI + -1
	if 3 < uint64(cJ) {
		goto q
	}
	switch base.I32_wrap_i64(cJ) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bc
	}
	cK = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(cK) {
		goto bd
	}
	cL = cK
be:
	X = f
	aW = cL
N:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aW
	B = *(*float64)(unsafe.Add(a, uint32(l8)))
	cO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto r
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bf
	}
	cQ = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(cQ) {
		goto bg
	}
	cR = cQ
bh:
	at = c
	aX = cR
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	fR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fP
	Fn2524(m, b+1048, b+376, b+360, b+344, 6, b+904)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	du = at
	dv = X
	dw = T
	dx = Q
	dy = N
	goto D
aN:
	if co == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fK
	eF = Fn3702(m, b+408)
	a = m.M
	if eF == 0 {
		goto h
	}
	goto E
n:
	N = q
	aT = cq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto K
a3:
	if base.F64_ge(x, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto n
	}
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bx = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
bj:
	cv = base.I64_extend_i32_u(bx) | -2212217395085312
	N = cv
	aT = cv
	goto K
a4:
	ct = 9221120237041090560
	goto a5
P:
	eH = 0
	bv = Fn3696(m, eH, 4)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = bv + eI
	cu = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(x, float64(0))
	if uint64(cu) < 4294967296 {
		goto bk
	}
	bw = 2
bl:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bw
	bx = bv
	goto bj
bk:
	bw = 1
	goto bl
o:
	Q = n
	aU = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto L
a6:
	if base.F64_ge(y, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto o
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bA = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
bn:
	cB = base.I64_extend_i32_u(bA) | -2212217395085312
	Q = cB
	aU = cB
	goto L
a7:
	cz = 9221120237041090560
	goto a8
Q:
	eJ = 0
	by = Fn3696(m, eJ, 4)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = by + eK
	cA = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(y, float64(0))
	if uint64(cA) < 4294967296 {
		goto bo
	}
	bz = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bz
	bA = by
	goto bn
bo:
	bz = 1
	goto bp
p:
	T = j
	aV = cC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto M
a9:
	if base.F64_ge(z, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto p
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bD = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
br:
	cH = base.I64_extend_i32_u(bD) | -2212217395085312
	T = cH
	aV = cH
	goto M
ba:
	cF = 9221120237041090560
	goto bb
R:
	eL = 0
	bB = Fn3696(m, eL, 4)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = bB + eM
	cG = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(z, float64(0))
	if uint64(cG) < 4294967296 {
		goto bs
	}
	bC = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bC
	bD = bB
	goto br
bs:
	bC = 1
	goto bt
q:
	X = f
	aW = cI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto N
bc:
	if base.F64_ge(A, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto q
	}
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bG = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
bv:
	cN = base.I64_extend_i32_u(bG) | -2212217395085312
	X = cN
	aW = cN
	goto N
bd:
	cL = 9221120237041090560
	goto be
S:
	eN = 0
	bE = Fn3696(m, eN, 4)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = bE + eO
	cM = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(A, float64(0))
	if uint64(cM) < 4294967296 {
		goto bw
	}
	bF = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bF
	bG = bE
	goto bv
bw:
	bF = 1
	goto bx
r:
	at = c
	aX = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto O
bf:
	if base.F64_ge(B, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto r
	}
by:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
bz:
	cT = base.I64_extend_i32_u(bJ) | -2212217395085312
	at = cT
	aX = cT
	goto O
bg:
	cR = 9221120237041090560
	goto bh
T:
	eP = 0
	bH = Fn3696(m, eP, 4)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bH + eQ
	cS = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(B, float64(0))
	if uint64(cS) < 4294967296 {
		goto bA
	}
	bI = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bI
	bJ = bH
	goto bz
bA:
	bI = 1
	goto bB
i:
	O = s
	aY = cV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto F
aO:
	if base.F64_ge(C, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto i
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bM = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
bD:
	c0 = base.I64_extend_i32_u(bM) | -2212217395085312
	O = c0
	aY = c0
	goto F
aP:
	cY = 9221120237041090560
	goto aQ
U:
	eT = 0
	bK = Fn3696(m, eT, 4)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = bK + eU
	cZ = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(C, float64(0))
	if uint64(cZ) < 4294967296 {
		goto bE
	}
	bL = 2
bF:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bL
	bM = bK
	goto bD
bE:
	bL = 1
	goto bF
j:
	R = p
	aZ = c1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto G
aR:
	if base.F64_ge(D, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto j
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
bH:
	c6 = base.I64_extend_i32_u(bP) | -2212217395085312
	R = c6
	aZ = c6
	goto G
aS:
	c4 = 9221120237041090560
	goto aT
V:
	eV = 0
	bN = Fn3696(m, eV, 4)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = bN + eW
	c5 = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(D, float64(0))
	if uint64(c5) < 4294967296 {
		goto bI
	}
	bO = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bO
	bP = bN
	goto bH
bI:
	bO = 1
	goto bJ
k:
	U = l
	a0 = c7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto H
aU:
	if base.F64_ge(E, float64(0)) == 0 {
		goto bK
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto k
	}
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	bS = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
bL:
	dc = base.I64_extend_i32_u(bS) | -2212217395085312
	U = dc
	a0 = dc
	goto H
aV:
	da = 9221120237041090560
	goto aW
W:
	eX = 0
	bQ = Fn3696(m, eX, 4)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = bQ + eY
	db = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(E, float64(0))
	if uint64(db) < 4294967296 {
		goto bM
	}
	bR = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bR
	bS = bQ
	goto bL
bM:
	bR = 1
	goto bN
l:
	Y = i
	a1 = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto I
aX:
	if base.F64_ge(F, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto l
	}
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	bV = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
bP:
	di = base.I64_extend_i32_u(bV) | -2212217395085312
	Y = di
	a1 = di
	goto I
aY:
	dg = 9221120237041090560
	goto aZ
X:
	eZ = 0
	bT = Fn3696(m, eZ, 4)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = bT + e0
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(F, float64(0))
	if uint64(dh) < 4294967296 {
		goto bQ
	}
	bU = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bU
	bV = bT
	goto bP
bQ:
	bU = 1
	goto bR
m:
	au = e
	a2 = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto J
a0:
	if base.F64_ge(G, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto m
	}
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
bT:
	do = base.I64_extend_i32_u(bY) | -2212217395085312
	au = do
	a2 = do
	goto J
a1:
	dm = 9221120237041090560
	goto a2
Y:
	e1 = 0
	bW = Fn3696(m, e1, 4)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = bW + e2
	dn = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(G, float64(0))
	if uint64(dn) < 4294967296 {
		goto bU
	}
	bX = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bX
	bY = bW
	goto bT
bU:
	bX = 1
	goto bV
aK:
	e8 = Fn3718(m, b1, b0)
	a = m.M
	w = e8
	goto aL
c:
	P = r
	bd = dz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto x
ar:
	if base.F64_ge(H, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto c
	}
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	b5 = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
bX:
	dE = base.I64_extend_i32_u(b5) | -2212217395085312
	P = dE
	bd = dE
	goto x
as:
	dC = 9221120237041090560
	goto at
Z:
	fb = 0
	b3 = Fn3696(m, fb, 4)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = b3 + fc
	dD = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(H, float64(0))
	if uint64(dD) < 4294967296 {
		goto bY
	}
	b4 = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b4
	b5 = b3
	goto bX
bY:
	b4 = 1
	goto bZ
d:
	S = o
	be = dF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto y
au:
	if base.F64_ge(I, float64(0)) == 0 {
		goto b0
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto d
	}
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	b8 = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
b1:
	dK = base.I64_extend_i32_u(b8) | -2212217395085312
	S = dK
	be = dK
	goto y
av:
	dI = 9221120237041090560
	goto aw
aa:
	fd = 0
	b6 = Fn3696(m, fd, 4)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = b6 + fe
	dJ = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(I, float64(0))
	if uint64(dJ) < 4294967296 {
		goto b2
	}
	b7 = 2
b3:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = b7
	b8 = b6
	goto b1
b2:
	b7 = 1
	goto b3
e:
	V = k
	bf = dL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto z
ax:
	if base.F64_ge(J, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto e
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	cb = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
b5:
	dQ = base.I64_extend_i32_u(cb) | -2212217395085312
	V = dQ
	bf = dQ
	goto z
ay:
	dO = 9221120237041090560
	goto az
ab:
	ff = 0
	b9 = Fn3696(m, ff, 4)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = b9 + fg
	dP = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(J, float64(0))
	if uint64(dP) < 4294967296 {
		goto b6
	}
	ca = 2
b7:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ca
	cb = b9
	goto b5
b6:
	ca = 1
	goto b7
f:
	Z = h
	bg = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto A
aA:
	if base.F64_ge(K, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto f
	}
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	ce = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
b9:
	dW = base.I64_extend_i32_u(ce) | -2212217395085312
	Z = dW
	bg = dW
	goto A
aB:
	dU = 9221120237041090560
	goto aC
ac:
	fh = 0
	cc = Fn3696(m, fh, 4)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = cc + fi
	dV = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(K, float64(0))
	if uint64(dV) < 4294967296 {
		goto ca
	}
	cd = 2
cb:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cd
	ce = cc
	goto b9
ca:
	cd = 1
	goto cb
g:
	aw = d
	bh = dX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto B
aD:
	if base.F64_ge(L, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto g
	}
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	ch = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
cd:
	d2 = base.I64_extend_i32_u(ch) | -2212217395085312
	aw = d2
	bh = d2
	goto B
aE:
	d0 = 9221120237041090560
	goto aF
ad:
	fj = 0
	cf = Fn3696(m, fj, 4)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = cf + fk
	d1 = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(L, float64(0))
	if uint64(d1) < 4294967296 {
		goto ce
	}
	cg = 2
cf:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cg
	ch = cf
	goto cd
ce:
	cg = 1
	goto cf
aI:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+1148))
	if fr == 2 {
		goto al
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = 4684208705883865088
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn1520(m, b+656, b+88, b+72, b+56, b+40)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gD
	Fn3714(m, b+24)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto v
am:
	ci = int32(gE)
	m.G0 = b
	cj = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = b + 588
	cl = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cl == 0 {
		goto ae
	}
	if ck == 0 {
		goto ae
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fv == ck {
		goto cg
	}
	aS = 0
ch:
	if aS != 0 {
		fw = *(*int32)(unsafe.Add(a, uint32(b)+3372))
		gF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
		gG = *(*int64)(unsafe.Add(a, uint32(b)+3352))
		gH = *(*int64)(unsafe.Add(a, uint32(b)+3344))
		gI = *(*int64)(unsafe.Add(a, uint32(b)+3336))
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
		gK = *(*int64)(unsafe.Add(a, uint32(b)+3320))
		gL = *(*int64)(unsafe.Add(a, uint32(b)+3312))
		gM = *(*int64)(unsafe.Add(a, uint32(b)+3304))
		gN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
		gO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
		gP = *(*int64)(unsafe.Add(a, uint32(b)+3280))
		gQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
		gR = *(*int64)(unsafe.Add(a, uint32(b)+3264))
		gS = *(*int64)(unsafe.Add(a, uint32(b)+3256))
		gT = *(*int64)(unsafe.Add(a, uint32(b)+3248))
		bj = aS
		h = gS
		d = gT
		k = gR
		o = gQ
		r = gP
		e = gO
		i = gN
		l = gM
		p = gL
		s = gK
		c = gJ
		f = gI
		j = gH
		n = gG
		q = gF
		ay = fw
		bk = cj
		goto af
	}
	Fn21(m, aR, cj)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	aS = cl
	goto ch
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ci, b, cj, ck, cl, cm, cn, co, E, cp, cq, cr, cs, F, af, d int32
	var ag, ah, G, w, ct, cu, cv, cw, q, cx, ai, x, aj, H, ak, r int32
	var al, y, cy, cz, cA, cB, cC, cD, z, cE, cF, cG, cH, cI, cJ, cK int32
	var am, I, A, J, cL, an, K, ao, j, k, L, cM, cN, cO, ap, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, N, cZ, c0, c1, c2, c3, p int32
	var c4, e, aq, ar, c5, O, c6, as, at, au, l, av, P, c7, c8, c9 int32
	var aw, da, db, dc, dd, de, df, dg, Q, h, dh, di, dj, dk, R, dl int32
	var dm, dn, do, dp, ax, dq, dr, ds, S, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, ay, az, T, B, dC, dD, dE, s, C, aA, dF, aB, dG, U int32
	var dH, dI, dJ, V, dK, i, dL, dM, dN, W, dO, dP, dQ, dR, X, dS int32
	var dT, dU, Y, dV, dW, dX, dY, Z, dZ, d0, d1, d2, aa, d3, d4, d5 int32
	var ab, d6, d7, d8, d9, ea, ac, eb, ec, ed int32
	var c, t, aC, ee, ef, eg, eh, ei, D, ej, ek, el, em, en, aD, eo int64
	var aE, ep, eq, er, es, n, aF, aG, et, eu, ev, ew, ex, ey, aH, ez int64
	var eA, eB, eC, eD, eE, eF, eG, aI, aJ, eH, eI, eJ, eK, aK, eL, eM int64
	var eN, eO, eP, eQ, u, aL, eR, eS, eT, eU, o, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, aM, aN int64
	var fe, aO, ff, fg, fh, fi, fj, fk, fl, fm, fn, aP, fo, fp, fq, fr int64
	var fs, ft, fu, fv, aQ, fw, fx, fy, fz, fA, fB, fC, fD, fE, ad, fF int64
	var fG, aR, fH, fI, fJ, fK, fL, fM, fN, aS, aT, fO, fP, aU, fQ, fR int64
	var fS, aV, aW, aX, aY, aZ, fT, fU, a0, fV, fW, a1, fX, fY, a2, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, a3, a4, gc, gd int64
	var ge, gf, gg, gh, a5, a6, gi, gj, a7, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, a8, gu, gv, gw, gx, gy, gz, gA, a9, ba, gB, gC, gD, gE int64
	var gF, gG, bb, bc, gH, gI, bd, gJ, gK, gL, gM, gN, be, gO, bf, bg int64
	var gP, gQ, gR, gS, bh, bi, gT, gU, gV, gW, gX, gY, bj, bk, gZ, g0 int64
	var bl, g1, g2, g3, g4, g5, bm, g6, bn, bo, g7, g8, g9, ha, bp, bq int64
	var hb, hc, hd, he, hf, hg, br, bs, hh, hi, bt, hj, hk, hl, hm, hn int64
	var bu, ho, bv, bw, hp, hq, hr, hs, ht, hu, bx, by, hv, hw, bz, hx int64
	var hy, hz, hA, hB, bA, hC, bB, bC, hD, hE, hF, hG, hH, hI, bD, bE int64
	var hJ, hK, hL, hM, bF, bG, hN, hO, hP, hQ, hR, hS, bH, bI, hT, hU int64
	var bJ, hV, bK, hW, hX, bL, hY, hZ, bM, h0, h1, bN, h2, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, ib, bO, ic, id, bP, ie, ig, bQ, ih, ii, bR int64
	var ij, ik, il, im, in, bS, io, ip, bT, iq, ir, bU, bV, is, it, iu int64
	var iv, iw, ix, bW, bX, iy, iz, iA, iB, bY, bZ, iC, iD, b0, iE, iF int64
	var iG, iH, iI, iJ, b1, iK, b2, b3, iL, iM, iN, iO, iP, iQ, b4, b5 int64
	var iR, iS, iT, iU, iV, iW, iX, iY, b6, b7, iZ, i0, i1, i2 int64
	var i3, i4, ae, i5, i6, i7, b8, b9, ca, f, cb, cc, cd, ce, i8, i9 float64
	var ja, cf, jb, v, jc, jd, je, cg, jf, jg, jh, ji, jj, jk, jl, jm float64
	var jn, jo, jp, jq, jr, js, g, ch, jt, ju, jv, jw, jx, jy, jz, jA float64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ float64
	var jR, jS float64
	_, _, _ = cA, cH, dh
	ci = m.G0
	b = ci - 4880
	m.G0 = b
	if 33030144 <= uint32(b+2832) {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cj-(b+2832)) < 131073 {
		goto y
	}
	Fn1438(m, b+2832)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
y:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aC = t & 4294967295
	if aC != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	i3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+base.I32_trunc_sat_f64_u(i3))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cm)
	E = l0
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	i4 = *(*float64)(unsafe.Add(a, uint32(E)))
	ae = base.F64_sub(float64(120), i4)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = ae
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(D) != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	i5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+base.I32_trunc_sat_f64_u(i5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(cq)
	F = b + 2800
A:
	i6 = *(*float64)(unsafe.Add(a, uint32(F)))
	af = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[5]))))
	G = ag * 12
	w = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	if uint32(ct) <= uint32(w) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))) = w + ah
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	cv = 72
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(w)>>4)))) = uint8(cv)
	q = w
V:
	cx = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ai + q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	aj = q + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	H = d + q
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(q)
	aE = aD & 4294967295
	if aE != 7 {
		z = ak
		goto g
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = base.I32_trunc_sat_f64_u(i7)
	al = d + r
	y = int32(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	if y == 0 {
		z = r
		goto g
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eq
	cy = Fn1807(m, b+1856)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		z = r
		goto g
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*int32)(unsafe.Add(a, _consts[18]))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cB+cC+y*24)+22)))
	if cD == 0 {
		goto W
	}
	z = r
g:
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = es
	Fn1605(m, b+2816, b+1840)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	cF = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(b8))))
	am = af
	I = z
	A = 65536
	b9 = b8
	J = cF
X:
	ca = base.F64_sub(ae, i6)
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	if J == 0 {
		ch = ca
		goto Y
	}
	an = d + I
	K = d + base.I32_trunc_sat_f64_u(b9)
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	j = am + d + 9
	f = ca
	k = 0
	L = d
Z:
	if A != 65536 {
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cM) <= uint32(k) {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cN) <= uint32(k) {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(L+cO)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = n
i:
	et = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = eu
ac:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if A == cR {
		goto d
	}
	if aE != 7 {
		goto ad
	}
	cS = *(*int32)(unsafe.Add(a, _consts[19]))
	if cS == cL {
		goto d
	}
ad:
	ev = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ey
	Fn1888(m, b+2448, b+1824, b+1808)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(aH+-1) {
		goto ae
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto d
	}
	g = f
b:
	aB = k + 1
	if J != aB {
		j = j + 12
		f = g
		k = aB
		L = L + 8
		goto Z
	}
	ch = g
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if dG != 0 {
		goto af
	}
	U = base.I32_wrap_i64(t)
	if U < 6 {
		goto j
	}
	jt = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jt) == 0) != 0 {
		goto j
	}
	if U|128 == 195 {
		goto j
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a9
	ba = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ba
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	Fn1776(m, b+2464, b+144, b+128)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gE
ag:
	bb = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bc
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	Fn1721(m, b+2464, b+112, b+96)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bd
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gJ
	if bd != 1 {
		goto B
	}
	if D != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	ju = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	jv = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_add(ju, jv)
k:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iY
ah:
	b6 = 4684365661168730112
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b7
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i0
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	Fn1721(m, b+2464, b+16, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
ai:
	m.G0 = b + 4880
	return
a:
	return
S:
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ef
	Fn2476(m, l0, b+1920)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if eg == 1 {
		E = l0
		goto z
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ei
	Fn1534(m, b+2464, b+1904)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	E = b + 2464
	goto z
T:
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ek
	Fn2476(m, b+2800, b+1888)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if el == 1 {
		F = b + 2800
		goto A
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = en
	Fn1534(m, b+2464, b+1872)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	F = b + 2464
	goto A
U:
	cw = Fn3718(m, ah, 72)
	a = m.M
	q = cw
	goto V
W:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, _consts[18]))
	cK = *(*int32)(unsafe.Add(a, uint32(cI+cJ+y*24)+8))
	am = cK + 8
	I = r
	A = y
	b9 = ae
	J = cG
	goto X
h:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aG
	goto i
aa:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if cP&4 == 0 {
		g = f
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aF == 5 {
		g = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aF
	cQ = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(cQ)
	goto ac
ab:
	if n&4398046511104 != 0 {
		ap = b + 2464
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
d:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eG
	Fn3828(m, b+2704, b+1776, 84000, 1674440)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aJ
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eH
	Fn2475(m, b+2752, b+1760, b+1744, b+1728)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(aK+-1) {
		goto aj
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto C
	}
	g = f
	goto b
ae:
	if aH == 0 {
		g = f
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eA
	cU = Fn3702(m, b+1792)
	a = m.M
	if cU == 0 {
		g = f
		goto b
	}
	goto d
C:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eO
	cY = Fn3808(m, b+1696, 90728, 8)
	a = m.M
	if cY != 0 {
		g = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == 72 {
		goto ak
	}
	if N != 7 {
		goto al
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if I != base.I32_trunc_sat_f64_u(i8) {
		goto c
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if A != cZ {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if c0 != base.I32_trunc_sat_f64_u(i9) {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c1 != c2 {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if c3&1 != 0 {
		goto c
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eQ
	p = b + 2720
	c4 = m.G0
	e = c4 - 48
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ja = *(*float64)(unsafe.Add(a, uint32(b+1632)))
	ar = aq + base.I32_trunc_sat_f64_u(ja)
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	O = aq + c5
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+6)))
	if c6 != 0 {
		goto am
	}
	as = O + k*20
	cf = *(*float64)(unsafe.Add(a, uint32(as)+8))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if u != 58 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	aL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(e))) = aL
	Fn3806(m, e+32, e)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(p))) = eS
D:
	m.G0 = e + 48
ao:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fl
	if aC != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(l4)))
	de = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jd))))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(de)
	Q = b + 2688
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	je = *(*float64)(unsafe.Add(a, uint32(Q)))
	cg = base.F64_sub(float64(120), je)
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cg
	h = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	dh = base.B2i32(h != 72)
	if h != 72 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	di = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jf))))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(di)
	R = b + 2656
F:
	jg = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_add(base.F64_sub(cg, jg), float64(-1))
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aQ
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aQ
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fy
	Fn553(m, b+2736, l1, b+1488, b+1472)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if h != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	dm = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jh))))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(dm)
as:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fE
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if base.I32_wrap_i64(ad) != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	do = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ji))))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(do)
	ax = 1
au:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if fI != 1 {
		goto G
	}
	if ax == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_add(jj, jk)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_add(jl, float64(2))
	S = b + 2656
H:
	jm = *(*float64)(unsafe.Add(a, uint32(S)))
	dt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if dt == 0 {
		goto aw
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aV
	Fn3828(m, b+2464, b+1344, 88560, 1173752)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aX
	if h < 6 {
		goto l
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jn) == 0) != 0 {
		goto l
	}
	if h|128 == 195 {
		goto l
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aZ
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fU
	a0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aZ
	Fn1776(m, b+2640, b+1328, b+1312)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
ax:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a1
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fY
	a2 = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a1
	Fn1721(m, b+2624, b+1296, b+1280)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if ad != 1 {
		goto I
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if fZ != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_add(jo, jp)
ay:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f9
	Fn2475(m, b+2464, b+1232, b+1216, b+1200)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gb
az:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gA
	g = base.F64_sub(f, jm)
	goto b
aj:
	if aK == 0 {
		g = f
		goto b
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eM
	cX = Fn3702(m, b+1712)
	a = m.M
	if cX == 0 {
		g = f
		goto b
	}
	goto C
e:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fj
	goto ao
f:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aN
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fe
	if base.I32_wrap_i64(aN) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(av)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aO
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ff
	Fn2168(m, b+2688, b+1648, l)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
aA:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fh
	goto e
m:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aM
	goto f
c:
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fb
	Fn2482(m, b+2464, b+1616, b+1600)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fd
	goto e
al:
	if N&-129 != 67 {
		goto c
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if e1 != 1 {
		goto c
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e5
	Fn1690(m, b+2464, b+1584, b+1568)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e7
	goto e
ak:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if eU != 1 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto J
	}
	l = base.I32_trunc_sat_f64_u(v)
aB:
	if 2147483646 < uint32(l) {
		goto K
	}
	if base.F64_ne(v, base.F64_convert_i32_u(l)) != 0 {
		goto K
	}
	jc = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = base.I32_trunc_sat_f64_u(jc)
	P = d + av
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(c7) <= uint32(l) {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(c8) <= uint32(l) {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+c9+l<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	goto f
am:
	at = k << 3
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(O+k+at&-64))))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eT
	jb = *(*float64)(unsafe.Add(a, uint32(O+at+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(p))) = jb
	goto D
an:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(p))) = cf
	goto D
J:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aD
	}
	au = 0
aE:
	l = au
	goto aB
aD:
	au = -1
	goto aE
K:
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eY
	Fn2482(m, b+2464, b+1680, b+1664)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e0
	goto e
aC:
	if o&4398046511104 != 0 {
		aw = b + 2464
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
ap:
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fn
	Fn2476(m, b+2464, b+1552)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aP
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fo
	if aP == 1 {
		Q = b + 2688
		goto E
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fq
	Fn1534(m, b+2464, b+1536)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Q = b + 2464
	goto E
aq:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fs
	Fn2476(m, b+2656, b+1520)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if ft == 1 {
		R = b + 2656
		goto F
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fv
	Fn1534(m, b+2464, b+1504)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	R = b + 2464
	goto F
ar:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fA
	Fn2476(m, b+2464, b+1456)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fC
	goto as
at:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fG
	Fn2476(m, b+2464, b+1440)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aR
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fH
	ax = base.B2i32(aR == 1)
	goto au
aF:
	aS = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aT
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aT
	Fn1985(m, b+2464, b+1392, b+1376)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aU
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fQ
	if aU == 1 {
		S = b + 2656
		goto H
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fS
	Fn1534(m, b+2464, b+1360)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	S = b + 2464
	goto H
G:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fM
	Fn1985(m, b+2672, b+1424, b+1408)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if fN != 1 {
		goto aF
	}
	goto av
aw:
	if h < 6 {
		goto n
	}
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jq) == 0) != 0 {
		goto n
	}
	if h|128 == 195 {
		goto n
	}
	a3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a4
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a4
	Fn1776(m, b+2464, b+1184, b+1168)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gf
aG:
	a5 = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a6
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	Fn1721(m, b+2464, b+1152, b+1136)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a7
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gk
	if ad != 1 {
		goto L
	}
	if a7 != 1 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	js = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_add(jr, js)
aH:
	ay = 72
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[5]))))
	T = ao * 12
	B = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	if uint32(dC) <= uint32(B) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6]))) = B + az
	dD = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(B)>>4)))) = uint8(ay)
	s = B
aJ:
	C = d + s
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s + 16
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gt
	Fn3790(m, s, aA, b+1088)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(s)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a8
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gw
	Fn1785(m, b+2464, b+1072, b+1056)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gy
	goto az
l:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fW
	goto ax
I:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f3
	Fn1985(m, b+2608, b+1264, b+1248)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto ay
n:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gh
	goto aG
L:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gp
	Fn1985(m, b+2464, b+1120, b+1104)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gr
	goto aH
aI:
	dE = Fn3718(m, az, ay)
	a = m.M
	s = dE
	goto aJ
af:
	i = base.I32_wrap_i64(t)
	if base.F64_gt(ch, float64(0)) == 0 {
		goto aK
	}
	if i < 6 {
		goto o
	}
	jx = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jx) == 0) != 0 {
		goto o
	}
	if i|128 == 195 {
		goto o
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bh
	bi = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bi
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gT
	Fn1776(m, b+2464, b+432, b+416)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gW
aL:
	bj = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bk
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	Fn1721(m, b+2464, b+400, b+384)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bl
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g1
	if bl != 1 {
		goto M
	}
	if D != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	jz = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_add(jy, jz)
p:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ix
aM:
	bW = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bX
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	Fn1721(m, b+2464, b+304, b+288)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iB
	bY = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iD
	Fn1671(m, b+2464, b+272, b+256)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b0
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if iF != 1 {
		goto N
	}
	if b0 != 1 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_add(jQ, jR)
q:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iQ
aN:
	b4 = 4684365661168730112
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b5
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn1721(m, b+2464, b+176, b+160)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iU
aO:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iW
	goto ai
j:
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gG
	goto ag
B:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gN
	Fn1985(m, b+2464, b+80, b+64)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = be
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gO
	V = base.I32_wrap_i64(be)
	if V < 6 {
		goto k
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jw) == 0) != 0 {
		goto k
	}
	if V|128 == 195 {
		goto k
	}
	bf = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bg
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn1776(m, b+2464, b+48, b+32)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gS
	goto ah
aK:
	if i < 6 {
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jB) == 0) != 0 {
		goto r
	}
	if i|128 == 195 {
		goto r
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bp
	bq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bq
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hb
	Fn1776(m, b+2464, b+1040, b+1024)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = he
aP:
	br = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bs
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	Fn1721(m, b+2464, b+1008, b+992)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bt
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hj
	if bt != 1 {
		goto O
	}
	if D != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	jD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_add(jC, jD)
s:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hu
aQ:
	bx = 4684204307837353984
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = by
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = by
	Fn1721(m, b+2464, b+912, b+896)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bz
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hx
	if t != 1 {
		goto P
	}
	if bz != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	jF = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	jG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_add(jF, jG)
t:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hI
aR:
	bD = 4684365111412916224
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bE
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bE
	Fn1721(m, b+2464, b+816, b+800)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hM
	if i < 6 {
		goto u
	}
	jI = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jI) == 0) != 0 {
		goto u
	}
	if i|128 == 195 {
		goto u
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bF
	bG = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bG
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hN
	Fn1776(m, b+2464, b+784, b+768)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hQ
aS:
	bH = 4684204307837353984
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hU
	Fn1721(m, b+2464, b+752, b+736)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bJ
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hV
	Z = base.I32_wrap_i64(bJ)
	if Z < 6 {
		goto v
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jJ) == 0) != 0 {
		goto v
	}
	if Z|128 == 195 {
		goto v
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bK
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hX
	bL = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	Fn1776(m, b+2592, b+720, b+704)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aT:
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bM
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h1
	bN = 4684365111412916224
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	Fn1721(m, b+2576, b+688, b+672)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h5
	Fn1671(m, b+2560, b+656, b+640)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if h6 != 1 {
		goto Q
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if h7 != 1 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_add(jK, jL)
w:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ig
aU:
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bQ
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ii
	bR = 4684204307837353984
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	Fn1721(m, b+2512, b+560, b+544)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if ij != 1 {
		goto R
	}
	if t != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	jO = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_add(jN, jO)
x:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ir
aV:
	bU = 4684365661168730112
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bV
	is = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	Fn1721(m, b+2464, b+464, b+448)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iv
	goto aO
o:
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gY
	goto aL
M:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g5
	Fn1985(m, b+2464, b+368, b+352)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bm
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g6
	W = base.I32_wrap_i64(bm)
	if W < 6 {
		goto p
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jA) == 0) != 0 {
		goto p
	}
	if W|128 == 195 {
		goto p
	}
	bn = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bo
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	Fn1776(m, b+2464, b+336, b+320)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ha
	goto aM
r:
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hg
	goto aP
O:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hn
	Fn1985(m, b+2464, b+976, b+960)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bu
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ho
	X = base.I32_wrap_i64(bu)
	if X < 6 {
		goto s
	}
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jE) == 0) != 0 {
		goto s
	}
	if X|128 == 195 {
		goto s
	}
	bv = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bw
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bw
	Fn1776(m, b+2464, b+944, b+928)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hs
	goto aQ
P:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hB
	Fn1985(m, b+2464, b+880, b+864)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bA
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hC
	Y = base.I32_wrap_i64(bA)
	if Y < 6 {
		goto t
	}
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jH) == 0) != 0 {
		goto t
	}
	if Y|128 == 195 {
		goto t
	}
	bB = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	Fn1776(m, b+2464, b+848, b+832)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hG
	goto aR
u:
	hR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hS
	goto aS
v:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hZ
	goto aT
Q:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ib
	Fn1985(m, b+2544, b+624, b+608)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if aa < 6 {
		goto w
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jM) == 0) != 0 {
		goto w
	}
	if aa|128 == 195 {
		goto w
	}
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bO
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = id
	bP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bO
	Fn1776(m, b+2528, b+592, b+576)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aU
R:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = in
	Fn1985(m, b+2496, b+528, b+512)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if ab < 6 {
		goto x
	}
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jP) == 0) != 0 {
		goto x
	}
	if ab|128 == 195 {
		goto x
	}
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bS
	io = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ip
	bT = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	Fn1776(m, b+2480, b+496, b+480)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aV
N:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iJ
	Fn1985(m, b+2464, b+240, b+224)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b1
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iK
	ac = base.I32_wrap_i64(b1)
	if ac < 6 {
		goto q
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.B2i32(ac == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jS) == 0) != 0 {
		goto q
	}
	if ac|128 == 195 {
		goto q
	}
	b2 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b3
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	Fn1776(m, b+2464, b+208, b+192)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iO
	goto aN
}
func Fn1075(m *base.Module, l0 int32) {
	a := m.M
	var gt, b, gu, gv, gw, g, aQ, aR, aB, D, gx, gy, gz, gA, c, gB int32
	var E, aS, aT, gC, aU, gD, aV, aW, gE, d, B, gF, gG, gH, gI, e int32
	var aX, gJ, aY, aZ, a0, a1, gK, a2, F, gL, gM, a3, gN, gO, gP, gQ int32
	var a4, a5, aC, G, gR, gS, gT, gU, q, gV, H, a6, a7, gW, a8, gX int32
	var a9, ba, gY, I, bb, k, bc, gZ, bd, be, g0, bf, g1, bg, J, g2 int32
	var g3, bh, g4, g5, g6, g7, bi, bj, aD, K, g8, g9, ha, hb, r, hc int32
	var L, bk, bl, hd, bm, he, bn, bo, hf, N, bp, bq, hg, br, bs, hh int32
	var bt, hi, bu, O, hj, hk, bv, hl, hm, hn, ho, bw, bx, aE, P, hp int32
	var hq, hr, hs, s, ht, Q, by, bz, hu, bA, hv, bB, bC, hw, R, bD int32
	var bE, hx, bF, bG, hy, bH, hz, bI, S, hA, hB, bJ, hC, hD, hE, hF int32
	var bK, bL, aF, T, hG, hH, hI, hJ, t, hK, U, bM, bN, hL, bO, hM int32
	var bP, bQ, hN, V, bR, bS, hO, bT, bU, bV, bW, hP, bX, W, hQ, hR int32
	var bY, hS, hT, hU, hV, bZ, b0, aG, X, hW, hX, hY, hZ, u, h0, Y int32
	var b1, b2, h1, b3, h2, b4, b5, h3, Z, b6, b7, h4, b8, b9, h5, ca int32
	var h6, cb, aa, h7, h8, cc, h9, ia, ib, ic, cd, ce, aH, ab, id, ie int32
	var ig, ih, v, ii, ac, cf, cg, ij, ch, ik, ci, cj, il, ad, ck, cl int32
	var im, cm, cn, in, co, io, cp, ae, ip, iq, cq, ir, is, it, iu, cr int32
	var cs, aI, af, iv, iw, ix, iy, w, iz, ag, ct, cu, iA, cv, iB, cw int32
	var cx, iC, ah, cy, cz, iD, cA, cB, iE, cC, iF, cD, ai, iG, iH, cE int32
	var iI, iJ, iK, iL, cF, cG, aJ, aj, iM, iN, iO, iP, x, iQ, ak, cH int32
	var cI, iR, cJ, iS, cK, cL, iT, al, cM, cN, iU, cO, iV, cP, iW, cQ int32
	var am, iX, iY, cR, iZ, i0, i1, i2, cS, cT, aK, an, i3, i4, i5, i6 int32
	var y, i7, ao, cU, cV, i8, cW, i9, cX, cY, ja, ap, cZ, c0, jb, c1 int32
	var c2, jc, c3, jd, c4, aq, je, jf, c5, jg, jh, ji, jj, c6, c7, aL int32
	var ar, jk, jl, jm, jn, z, jo, as, c8, c9, jp, da, jq, db, dc, jr int32
	var at, dd, de, js, df, jt, ju, jv, jw, jx, jy, jz, jA, dg, dh, jB int32
	var di, jC, jD, jE, jF, C, aM, jG, i, dj, jH, dk, aN, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, dl, dm, jQ, jR, jS, jT, dn, do, jU, dp, jV int32
	var dq, dr, jW, ds, jX, dt, jY, du, jZ, dv, dw, j0, dx, j1, dy, j2 int32
	var j3, j4, dz, dA, aO, au, j5, j6, j7, j8, f, dB, j9, av, dC, dD int32
	var ka, dE, dF, dG, kb, dH, kc, dI, kd, dJ, ke, dK, kf, dL, kg, kh int32
	var ki, kj, kk, kl, km, dM, kn, dN, dO, dP, ko, dQ, dR, dS, kp, dT int32
	var dU, dV, kq, dW, kr, dX, ks, dY, kt, dZ, ku, d0, kv, d1, kw, d2 int32
	var kx, d3, ky, d4, kz, d5, d6, kA, d7, d8, d9, kB, ea, kC, eb, kD int32
	var ec, kE, ed, kF, ee, kG, ef, kH, eg, kI, eh, kJ, ei, ej, ek, kK int32
	var el, kL, kM, kN, kO, em, kP, en, eo, kQ, ep, kR, eq, kS, er, kT int32
	var es, kU, et, kV, eu, kW, kX, kY, kZ int32
	var h, ev, ew, k0, ex, ey, k1, k2, k3, ez, eA, k4, k5, eB, k6, k7 int64
	var k8, eC, eD, k9, la, eE, lb, lc, ld, eF, eG, le, lf, eH, lg, lh int64
	var li, eI, eJ, lj, lk, eK, ll, lm, ln, eL, eM, lo, lp, eN, lq, lr int64
	var ls, eO, eP, lt, lu, eQ, lv, lw, lx, eR, eS, ly, lz, eT, lA, lB int64
	var lC, eU, eV, lD, lE, eW, lF, lG, lH, eX, eY, lI, lJ, eZ, lK, lL int64
	var lM, e0, e1, aw, lN, lO, l, lP, lQ, e2, ax, lR, lS, e3, e4, n int64
	var e5, ay, lT, lU, e6, e7, o, e8, az, lV, lW, e9, fa, p, fb, fc int64
	var lX, lY, lZ, l1, l2, fd, l3, fe, l4, l5, ff, fg, l6, l7, l8, l9 int64
	var fh, A, fi, fj, fk, fl, ma, mb, mc, md, me, mf, fm, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, fn, fo, mq, mr, ms, mt, fp, fq, fr int64
	var mu, mv, mw, fs, ft, fu, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int64
	var mH, fv, mI, fw, mJ, fx, mK, fy, mL, mM, mN, fz, fA, mO, mP, fB int64
	var fC, mQ, mR, fD, fE, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int64
	var m3, fF, m4, aA, fG, m5, fH, m6, fI, m7, fJ, m8, fK, m9, fL, na int64
	var j, fM, nb, nc, nd, ne, nf, fN, ng, fO, nh, fP, ni, fQ, nj, fR int64
	var nk, fS, nl, fT, nm, nn, no, np, nq, nr, ns, aP, nt, nu, nv, fU int64
	var nw, nx, ny, nz, nA, fV, nB, nC, nD, nE, nF, fW, nG, fX int64
	var nH, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc float64
	var gd, ge, gf, gg, gh, gi, gj, nI, nJ, nK, nL, gk, gl, gm, nM, nN float64
	var gn, gp, gq, gr, gs, nO, nP, nQ, nR float64
	gt = m.G0
	b = gt - 6928
	m.G0 = b
	if 33030144 <= uint32(b+2832) {
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gu-(b+2832)) < 131073 {
		goto e
	}
	Fn1438(m, b+2832)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h
	gw = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[5]))))
	aB = aQ * 12
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	gx = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[7])))
	if uint32(gx) <= uint32(D) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6]))) = D + aR
	gy = *(*int32)(unsafe.Add(a, _consts[8]))
	gz = 37
	*(*uint8)(unsafe.Add(a, uint32(gy+int32(uint32(D)>>4)))) = uint8(gz)
	c = D
w:
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gB+c))) = gw
	E = c + 32
	aS = 0
x:
	aT = 0
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = gC + E
	*(*uint8)(unsafe.Add(a, uint32(aU+-16))) = uint8(aT)
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(aU+-24))) = ev
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = gD + E
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(aV+-8))) = ev
	aW = aS + 2
	if 24 != aW {
		E = E + 32
		aS = aW
		goto x
	}
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gE+c)+4)) = 24
	d = g + c
	B = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 4679893122744844288
	Fn3745(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4679894222256472064
	Fn3745(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4679895871523913728
	Fn3745(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4679896421279727616
	Fn3745(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 4679896971035541504
	Fn3745(m, c)
	a = m.M
	gF = Fn1841(m)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(gF)
	ew = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ew
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k0
	Fn3828(m, b+4880, b+1728, 84000, 1052216)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ex)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = nH
	if uint32(base.I32_wrap_i64(ex)) < 3 {
		goto y
	}
	Fn3745(m, c)
	a = m.M
y:
	gI = 0
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	aX = Fn3696(m, gI, 6)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = aX + gJ
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = e + 4
	aZ = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = base.F64_convert_i32_u(aX)
	Fn3745(m, c)
	a = m.M
	a0 = 0
	a1 = Fn3696(m, a0, aZ)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = a1 + gK
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2))) = e + 7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	fY = base.F64_convert_i32_u(a1)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = fY
	Fn1522(m, b+2800, 2)
	a = m.M
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	F = g + base.I32_trunc_sat_f64_u(fZ)
	gL = 6
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(gL)
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = fY
	gM = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gM)
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	if a3 != 0 {
		goto z
	}
	gN = Fn3796(m, 94208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(gN)
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ey
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k3
	Fn2031(m, b+4880, b+1712, 1056536, b+1696)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
A:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(gP-(b+4880)) < 131073 {
		goto f
	}
	Fn1438(m, b+4880)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[5]))))
	aC = a4 * 12
	G = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6])))
	gR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	if uint32(gR) <= uint32(G) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6]))) = G + a5
	gS = *(*int32)(unsafe.Add(a, _consts[8]))
	gT = 37
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(G)>>4)))) = uint8(gT)
	q = G
C:
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gV+q))) = c
	H = q + 32
	a6 = 0
D:
	a7 = 0
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = gW + H
	*(*uint8)(unsafe.Add(a, uint32(a8+-16))) = uint8(a7)
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(a8+-24))) = eA
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = gX + H
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(a9+-8))) = eA
	ba = a6 + 2
	if 2 != ba {
		H = H + 32
		a6 = ba
		goto D
	}
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gY+q)+4)) = 2
	I = g + q
	*(*uint8)(unsafe.Add(a, uint32(I)+32)) = uint8(ez)
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = fZ
	if uint32(base.I32_wrap_i64(ez)) < 3 {
		goto E
	}
	Fn3745(m, q)
	a = m.M
E:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	k = e + 3
	bc = Fn3696(m, bb, 6)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = bc + gZ
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(bd))) = k
	be = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(be)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = base.F64_convert_i32_u(bc)
	Fn3745(m, c)
	a = m.M
	g0 = 0
	bf = Fn3696(m, g0, be)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = bf + g1
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bg))) = e + 119
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	f0 = base.F64_convert_i32_u(bf)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f0
	Fn1522(m, b+4880, 2)
	a = m.M
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = k5
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	J = g + base.I32_trunc_sat_f64_u(f1)
	g2 = 6
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(g2)
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = f0
	g3 = 1
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(g3)
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	if bh != 0 {
		goto F
	}
	g4 = Fn3796(m, 94264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(g4)
	eB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eB
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k8
	Fn2031(m, b+4880, b+1680, 1056608, b+1664)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
G:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g6-(b+4880)) < 131073 {
		goto g
	}
	Fn1438(m, b+4880)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
g:
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[5]))))
	aD = bi * 12
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	if uint32(g8) <= uint32(K) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6]))) = K + bj
	g9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ha = 37
	*(*uint8)(unsafe.Add(a, uint32(g9+int32(uint32(K)>>4)))) = uint8(ha)
	r = K
I:
	hc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hc+r))) = c
	L = r + 32
	bk = 0
J:
	bl = 0
	hd = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = hd + L
	*(*uint8)(unsafe.Add(a, uint32(bm+-16))) = uint8(bl)
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(bm+-24))) = eD
	he = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = he + L
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(bn+-8))) = eD
	bo = bk + 2
	if 2 != bo {
		L = L + 32
		bk = bo
		goto J
	}
	hf = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hf+r)+4)) = 2
	N = g + r
	*(*uint8)(unsafe.Add(a, uint32(N)+32)) = uint8(eC)
	*(*float64)(unsafe.Add(a, uint32(N)+24)) = f1
	if uint32(base.I32_wrap_i64(eC)) < 3 {
		goto K
	}
	Fn3745(m, r)
	a = m.M
K:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	bq = Fn3696(m, bp, 6)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	br = bq + hg
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(br))) = k
	bs = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(bs)
	f2 = base.F64_convert_i32_u(bq)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = f2
	Fn3745(m, c)
	a = m.M
	hh = 0
	bt = Fn3696(m, hh, bs)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = bt + hi
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bu))) = e + 120
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	f3 = base.F64_convert_i32_u(bt)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f3
	Fn1522(m, b+4880, 2)
	a = m.M
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = la
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	O = g + base.I32_trunc_sat_f64_u(f4)
	hj = 6
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(hj)
	*(*float64)(unsafe.Add(a, uint32(O)+24)) = f3
	hk = 1
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(hk)
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	if bv != 0 {
		goto L
	}
	hl = Fn3796(m, 99128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(hl)
	eE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eE
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ld
	Fn2031(m, b+4880, b+1648, 1057472, b+1632)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
M:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hn-(b+4880)) < 131073 {
		goto h
	}
	Fn1438(m, b+4880)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
h:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[5]))))
	aE = bw * 12
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	hp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	if uint32(hp) <= uint32(P) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6]))) = P + bx
	hq = *(*int32)(unsafe.Add(a, _consts[8]))
	hr = 37
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(P)>>4)))) = uint8(hr)
	s = P
O:
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ht+s))) = c
	Q = s + 32
	by = 0
P:
	bz = 0
	hu = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = hu + Q
	*(*uint8)(unsafe.Add(a, uint32(bA+-16))) = uint8(bz)
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(bA+-24))) = eG
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = hv + Q
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(bB+-8))) = eG
	bC = by + 2
	if 2 != bC {
		Q = Q + 32
		by = bC
		goto P
	}
	hw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hw+s)+4)) = 2
	R = g + s
	*(*uint8)(unsafe.Add(a, uint32(R)+32)) = uint8(eF)
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = f4
	if uint32(base.I32_wrap_i64(eF)) < 3 {
		goto Q
	}
	Fn3745(m, s)
	a = m.M
Q:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	bE = Fn3696(m, bD, 6)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = bE + hx
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(bF))) = k
	bG = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(bG)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(bE)
	Fn3745(m, c)
	a = m.M
	hy = 0
	bH = Fn3696(m, hy, bG)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = bH + hz
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bI))) = e + 143
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	f5 = base.F64_convert_i32_u(bH)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f5
	Fn1522(m, b+4880, 2)
	a = m.M
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lf
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	S = g + base.I32_trunc_sat_f64_u(f6)
	hA = 6
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(hA)
	*(*float64)(unsafe.Add(a, uint32(S)+24)) = f5
	hB = 1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(hB)
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	if bJ != 0 {
		goto R
	}
	hC = Fn3796(m, 99192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(hC)
	eH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eH
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = li
	Fn2031(m, b+4880, b+1616, 1057544, b+1600)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
S:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hE-(b+4880)) < 131073 {
		goto i
	}
	Fn1438(m, b+4880)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
i:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[5]))))
	aF = bK * 12
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	hG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	if uint32(hG) <= uint32(T) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))) = T + bL
	hH = *(*int32)(unsafe.Add(a, _consts[8]))
	hI = 37
	*(*uint8)(unsafe.Add(a, uint32(hH+int32(uint32(T)>>4)))) = uint8(hI)
	t = T
U:
	hK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hK+t))) = c
	U = t + 32
	bM = 0
V:
	bN = 0
	hL = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = hL + U
	*(*uint8)(unsafe.Add(a, uint32(bO+-16))) = uint8(bN)
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(bO+-24))) = eJ
	hM = *(*int32)(unsafe.Add(a, _consts[1]))
	bP = hM + U
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(bP+-8))) = eJ
	bQ = bM + 2
	if 2 != bQ {
		U = U + 32
		bM = bQ
		goto V
	}
	hN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hN+t)+4)) = 2
	V = g + t
	*(*uint8)(unsafe.Add(a, uint32(V)+32)) = uint8(eI)
	*(*float64)(unsafe.Add(a, uint32(V)+24)) = f6
	if uint32(base.I32_wrap_i64(eI)) < 3 {
		goto W
	}
	Fn3745(m, t)
	a = m.M
W:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	bS = Fn3696(m, bR, 6)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = bS + hO
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(bT))) = k
	bU = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+208)) = uint8(bU)
	f7 = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = f7
	Fn3745(m, c)
	a = m.M
	bV = 0
	bW = Fn3696(m, bV, bU)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = bW + hP
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX))) = e + 144
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	f8 = base.F64_convert_i32_u(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = f8
	Fn1522(m, b+4880, 2)
	a = m.M
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lk
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	W = g + base.I32_trunc_sat_f64_u(f9)
	hQ = 6
	*(*uint8)(unsafe.Add(a, uint32(W)+16)) = uint8(hQ)
	*(*float64)(unsafe.Add(a, uint32(W)+24)) = f8
	hR = 1
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(hR)
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	if bY != 0 {
		goto X
	}
	hS = Fn3796(m, 100088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(hS)
	eK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eK
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ln
	Fn2031(m, b+4880, b+1584, 1057976, b+1568)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
Y:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto j
	}
	hU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hU-(b+4880)) < 131073 {
		goto j
	}
	Fn1438(m, b+4880)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
j:
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[5]))))
	aG = bZ * 12
	X = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	hW = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	if uint32(hW) <= uint32(X) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6]))) = X + b0
	hX = *(*int32)(unsafe.Add(a, _consts[8]))
	hY = 37
	*(*uint8)(unsafe.Add(a, uint32(hX+int32(uint32(X)>>4)))) = uint8(hY)
	u = X
aa:
	h0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h0+u))) = c
	Y = u + 32
	b1 = 0
ab:
	b2 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = h1 + Y
	*(*uint8)(unsafe.Add(a, uint32(b3+-16))) = uint8(b2)
	eM = 0
	*(*int64)(unsafe.Add(a, uint32(b3+-24))) = eM
	h2 = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = h2 + Y
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(b4+-8))) = eM
	b5 = b1 + 2
	if 2 != b5 {
		Y = Y + 32
		b1 = b5
		goto ab
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h3+u)+4)) = 2
	Z = g + u
	*(*uint8)(unsafe.Add(a, uint32(Z)+32)) = uint8(eL)
	*(*float64)(unsafe.Add(a, uint32(Z)+24)) = f9
	if uint32(base.I32_wrap_i64(eL)) < 3 {
		goto ac
	}
	Fn3745(m, u)
	a = m.M
ac:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	b7 = Fn3696(m, b6, 6)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = b7 + h4
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b8))) = k
	b9 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(b9)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = base.F64_convert_i32_u(b7)
	Fn3745(m, c)
	a = m.M
	h5 = 0
	ca = Fn3696(m, h5, b9)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = ca + h6
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cb))) = e + 170
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	ga = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = ga
	Fn1522(m, b+4880, 2)
	a = m.M
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lp
	gb = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	aa = g + base.I32_trunc_sat_f64_u(gb)
	h7 = 6
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(h7)
	*(*float64)(unsafe.Add(a, uint32(aa)+24)) = ga
	h8 = 1
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(h8)
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	if cc != 0 {
		goto ad
	}
	h9 = Fn3796(m, 100152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(h9)
	eN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eN
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ls
	Fn2031(m, b+4880, b+1552, 1058048, b+1536)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
ae:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto k
	}
	ib = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ib-(b+4880)) < 131073 {
		goto k
	}
	Fn1438(m, b+4880)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
k:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[5]))))
	aH = cd * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	id = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	if uint32(id) <= uint32(ab) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6]))) = ab + ce
	ie = *(*int32)(unsafe.Add(a, _consts[8]))
	ig = 37
	*(*uint8)(unsafe.Add(a, uint32(ie+int32(uint32(ab)>>4)))) = uint8(ig)
	v = ab
ag:
	ii = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ii+v))) = c
	ac = v + 32
	cf = 0
ah:
	cg = 0
	ij = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = ij + ac
	*(*uint8)(unsafe.Add(a, uint32(ch+-16))) = uint8(cg)
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(ch+-24))) = eP
	ik = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = ik + ac
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(ci+-8))) = eP
	cj = cf + 2
	if 2 != cj {
		ac = ac + 32
		cf = cj
		goto ah
	}
	il = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(il+v)+4)) = 2
	ad = g + v
	*(*uint8)(unsafe.Add(a, uint32(ad)+32)) = uint8(eO)
	*(*float64)(unsafe.Add(a, uint32(ad)+24)) = gb
	if uint32(base.I32_wrap_i64(eO)) < 3 {
		goto ai
	}
	Fn3745(m, v)
	a = m.M
ai:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	cl = Fn3696(m, ck, 6)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = cl + im
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cm))) = k
	cn = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+192)) = uint8(cn)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = base.F64_convert_i32_u(cl)
	Fn3745(m, c)
	a = m.M
	in = 0
	co = Fn3696(m, in, cn)
	a = m.M
	io = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = co + io
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cp))) = e + 171
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	gc = base.F64_convert_i32_u(co)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = gc
	Fn1522(m, b+4880, 2)
	a = m.M
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lu
	gd = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ae = g + base.I32_trunc_sat_f64_u(gd)
	ip = 6
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(ip)
	*(*float64)(unsafe.Add(a, uint32(ae)+24)) = gc
	iq = 1
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(iq)
	cq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	if cq != 0 {
		goto aj
	}
	ir = Fn3796(m, 204272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ir)
	eQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eQ
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = lx
	Fn2031(m, b+4880, b+1520, 1078568, b+1504)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
ak:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto l
	}
	it = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(it-(b+4880)) < 131073 {
		goto l
	}
	Fn1438(m, b+4880)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
l:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[5]))))
	aI = cr * 12
	af = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	iv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7])))
	if uint32(iv) <= uint32(af) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6]))) = af + cs
	iw = *(*int32)(unsafe.Add(a, _consts[8]))
	ix = 37
	*(*uint8)(unsafe.Add(a, uint32(iw+int32(uint32(af)>>4)))) = uint8(ix)
	w = af
am:
	iz = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(iz+w))) = c
	ag = w + 32
	ct = 0
an:
	cu = 0
	iA = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = iA + ag
	*(*uint8)(unsafe.Add(a, uint32(cv+-16))) = uint8(cu)
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(cv+-24))) = eS
	iB = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = iB + ag
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(cw+-8))) = eS
	cx = ct + 2
	if 2 != cx {
		ag = ag + 32
		ct = cx
		goto an
	}
	iC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(iC+w)+4)) = 2
	ah = g + w
	*(*uint8)(unsafe.Add(a, uint32(ah)+32)) = uint8(eR)
	*(*float64)(unsafe.Add(a, uint32(ah)+24)) = gd
	if uint32(base.I32_wrap_i64(eR)) < 3 {
		goto ao
	}
	Fn3745(m, w)
	a = m.M
ao:
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 0
	cz = Fn3696(m, cy, 6)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, _consts[1]))
	cA = cz + iD
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cA))) = k
	cB = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(cB)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = base.F64_convert_i32_u(cz)
	Fn3745(m, c)
	a = m.M
	iE = 0
	cC = Fn3696(m, iE, cB)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = cC + iF
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cD))) = e + 1367
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	ge = base.F64_convert_i32_u(cC)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = ge
	Fn1522(m, b+4880, 2)
	a = m.M
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lz
	gf = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	ai = g + base.I32_trunc_sat_f64_u(gf)
	iG = 6
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(iG)
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = ge
	iH = 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(iH)
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	if cE != 0 {
		goto ap
	}
	iI = Fn3796(m, 204336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(iI)
	eT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eT
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lC
	Fn2031(m, b+4880, b+1488, 1078640, b+1472)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
aq:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto m
	}
	iK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(iK-(b+4880)) < 131073 {
		goto m
	}
	Fn1438(m, b+4880)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
m:
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[5]))))
	aJ = cF * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	iM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	if uint32(iM) <= uint32(aj) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6]))) = aj + cG
	iN = *(*int32)(unsafe.Add(a, _consts[8]))
	iO = 37
	*(*uint8)(unsafe.Add(a, uint32(iN+int32(uint32(aj)>>4)))) = uint8(iO)
	x = aj
as:
	iQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(iQ+x))) = c
	ak = x + 32
	cH = 0
at:
	cI = 0
	iR = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = iR + ak
	*(*uint8)(unsafe.Add(a, uint32(cJ+-16))) = uint8(cI)
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(cJ+-24))) = eV
	iS = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = iS + ak
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(cK+-8))) = eV
	cL = cH + 2
	if 2 != cL {
		ak = ak + 32
		cH = cL
		goto at
	}
	iT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(iT+x)+4)) = 2
	al = g + x
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(eU)
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = gf
	if uint32(base.I32_wrap_i64(eU)) < 3 {
		goto au
	}
	Fn3745(m, x)
	a = m.M
au:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	cN = Fn3696(m, cM, 6)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, _consts[1]))
	cO = cN + iU
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(cO))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(cN)
	iV = 0
	cP = Fn3696(m, iV, 6)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = cP + iW
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e + 1368
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	gg = base.F64_convert_i32_u(cP)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = gg
	Fn1522(m, b+4880, 2)
	a = m.M
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lE
	gh = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	am = g + base.I32_trunc_sat_f64_u(gh)
	iX = 6
	*(*uint8)(unsafe.Add(a, uint32(am)+16)) = uint8(iX)
	*(*float64)(unsafe.Add(a, uint32(am)+24)) = gg
	iY = 1
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(iY)
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	if cR != 0 {
		goto av
	}
	iZ = Fn3796(m, 205272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(iZ)
	eW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eW
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = lH
	Fn2031(m, b+4880, b+1456, 1079720, b+1440)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
aw:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto n
	}
	i1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i1-(b+4880)) < 131073 {
		goto n
	}
	Fn1438(m, b+4880)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
n:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[5]))))
	aK = cS * 12
	an = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6])))
	i3 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[7])))
	if uint32(i3) <= uint32(an) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[6]))) = an + cT
	i4 = *(*int32)(unsafe.Add(a, _consts[8]))
	i5 = 37
	*(*uint8)(unsafe.Add(a, uint32(i4+int32(uint32(an)>>4)))) = uint8(i5)
	y = an
ay:
	i7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(i7+y))) = c
	ao = y + 32
	cU = 0
az:
	cV = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
	cW = i8 + ao
	*(*uint8)(unsafe.Add(a, uint32(cW+-16))) = uint8(cV)
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(cW+-24))) = eY
	i9 = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = i9 + ao
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(cV)
	*(*int64)(unsafe.Add(a, uint32(cX+-8))) = eY
	cY = cU + 2
	if 2 != cY {
		ao = ao + 32
		cU = cY
		goto az
	}
	ja = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ja+y)+4)) = 2
	ap = g + y
	*(*uint8)(unsafe.Add(a, uint32(ap)+32)) = uint8(eX)
	*(*float64)(unsafe.Add(a, uint32(ap)+24)) = gh
	if uint32(base.I32_wrap_i64(eX)) < 3 {
		goto aA
	}
	Fn3745(m, y)
	a = m.M
aA:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+16)) = uint8(cZ)
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	c0 = Fn3696(m, cZ, 6)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = c0 + jb
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c1))) = k
	c2 = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(c2)
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = base.F64_convert_i32_u(c0)
	Fn3745(m, c)
	a = m.M
	jc = 0
	c3 = Fn3696(m, jc, c2)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, _consts[1]))
	c4 = c3 + jd
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c4))) = e + 1389
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 6
	gi = base.F64_convert_i32_u(c3)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = gi
	Fn1522(m, b+4880, 2)
	a = m.M
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lJ
	gj = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	aq = g + base.I32_trunc_sat_f64_u(gj)
	je = 6
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(je)
	*(*float64)(unsafe.Add(a, uint32(aq)+24)) = gi
	jf = 1
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(jf)
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	if c5 != 0 {
		goto aB
	}
	jg = Fn3796(m, 205336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(jg)
	eZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eZ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lM
	Fn2031(m, b+4880, b+1424, 1079792, b+1408)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
aC:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 33030144 <= uint32(b+4880) {
		goto o
	}
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ji-(b+4880)) < 131073 {
		goto o
	}
	Fn1438(m, b+4880)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
o:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[5]))))
	aL = c6 * 12
	ar = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[6])))
	jk = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	if uint32(jk) <= uint32(ar) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[6]))) = ar + c7
	jl = *(*int32)(unsafe.Add(a, _consts[8]))
	jm = 37
	*(*uint8)(unsafe.Add(a, uint32(jl+int32(uint32(ar)>>4)))) = uint8(jm)
	z = ar
aE:
	jo = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jo+z))) = c
	as = z + 32
	c8 = 0
aF:
	c9 = 0
	jp = *(*int32)(unsafe.Add(a, _consts[1]))
	da = jp + as
	*(*uint8)(unsafe.Add(a, uint32(da+-16))) = uint8(c9)
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(da+-24))) = e1
	jq = *(*int32)(unsafe.Add(a, _consts[1]))
	db = jq + as
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(c9)
	*(*int64)(unsafe.Add(a, uint32(db+-8))) = e1
	dc = c8 + 2
	if 2 != dc {
		as = as + 32
		c8 = dc
		goto aF
	}
	jr = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(jr+z)+4)) = 2
	at = g + z
	*(*uint8)(unsafe.Add(a, uint32(at)+32)) = uint8(e0)
	*(*float64)(unsafe.Add(a, uint32(at)+24)) = gj
	if uint32(base.I32_wrap_i64(e0)) < 3 {
		goto aG
	}
	Fn3745(m, z)
	a = m.M
aG:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(dd)
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	de = Fn3696(m, dd, 6)
	a = m.M
	js = *(*int32)(unsafe.Add(a, _consts[1]))
	df = de + js
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(df))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 6
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(de)
	lN = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lO
	Fn2486(m, b+2816, b+1392, b+1376)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = l
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lQ
	Fn1076(m, b+4880, c, b+1360, b+1344, b+1328)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	nI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(e2)
	*(*float64)(unsafe.Add(a, uint32(d)+312)) = nI
	if uint32(base.I32_wrap_i64(e2)) < 3 {
		goto aH
	}
	Fn3745(m, c)
	a = m.M
aH:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ax
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ax
	Fn2486(m, b+4880, b+1312, b+1296)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = e4
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e3
	Fn1076(m, b+4880, c, b+1280, b+1264, b+1248)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(e5)
	*(*float64)(unsafe.Add(a, uint32(d)+360)) = nJ
	if uint32(base.I32_wrap_i64(e5)) < 3 {
		goto aI
	}
	Fn3745(m, c)
	a = m.M
aI:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ay
	lT = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ay
	Fn2486(m, b+4880, b+1232, b+1216)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = e7
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e6
	Fn1076(m, b+2720, c, b+1200, b+1184, b+1168)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	nK = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = nK
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*uint8)(unsafe.Add(a, uint32(d)+256)) = uint8(e8)
	if uint32(base.I32_wrap_i64(e8)) < 3 {
		goto aJ
	}
	Fn3745(m, c)
	a = m.M
aJ:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = az
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = az
	Fn2486(m, b+4880, b+1152, b+1136)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fa
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e9
	Fn1076(m, b+4880, c, b+1120, b+1104, b+1088)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(fb)
	*(*float64)(unsafe.Add(a, uint32(d)+264)) = nL
	if uint32(base.I32_wrap_i64(fb)) < 3 {
		goto aK
	}
	Fn3745(m, c)
	a = m.M
aK:
	dg = 0
	dh = Fn3696(m, dg, 6)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, _consts[1]))
	di = dh + jB
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(di))) = e + 1420
	gk = base.F64_convert_i32_u(dh)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = gk
	fc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fc
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = lX
	Fn3828(m, b+4880, b+1072, 376, 1470032)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lZ
	l1 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l1
	l2 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l2
	Fn3828(m, b+4880, b+1056, 89192, 1470104)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fd
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = l3
	if base.I32_wrap_i64(fd) != 7 {
		goto p
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(fe+-1) {
		goto aL
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) != 1 {
		goto c
	}
p:
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l9
	C = b + 2224
	aM = b + 1024
	jG = m.G0
	i = jG - 48
	m.G0 = i
	dj = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if dj == 6 {
		goto aM
	}
	if dj != 33 {
		goto aN
	}
	jH = 0
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	nM = *(*float64)(unsafe.Add(a, uint32(aM)))
	aN = dk + base.I32_trunc_sat_f64_u(nM)
	jI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if jI == jH {
		goto aO
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if jJ != 0 {
		goto aP
	}
aO:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = fh
b:
	fj = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fk
	*(*int64)(unsafe.Add(a, uint32(i))) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fj
	Fn1902(m, C, i)
	a = m.M
q:
	m.G0 = i + 48
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(fl+-1) {
		goto aQ
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	gp = float64(0)
	if base.F64_gt(gn, gp)|base.F64_lt(gn, gp) == 1 {
		goto r
	}
s:
	Fn3716(m, 42, 205456)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
v:
	gA = Fn3718(m, aR, 37)
	a = m.M
	c = gA
	goto w
z:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(a3)
	goto A
B:
	gU = Fn3718(m, a5, 37)
	a = m.M
	q = gU
	goto C
F:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(bh)
	goto G
H:
	hb = Fn3718(m, bj, 37)
	a = m.M
	r = hb
	goto I
L:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(bv)
	goto M
N:
	hs = Fn3718(m, bx, 37)
	a = m.M
	s = hs
	goto O
R:
	*(*uint16)(unsafe.Add(a, uint32(S)+6)) = uint16(bJ)
	goto S
T:
	hJ = Fn3718(m, bL, 37)
	a = m.M
	t = hJ
	goto U
X:
	*(*uint16)(unsafe.Add(a, uint32(W)+6)) = uint16(bY)
	goto Y
Z:
	hZ = Fn3718(m, b0, 37)
	a = m.M
	u = hZ
	goto aa
ad:
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(cc)
	goto ae
af:
	ih = Fn3718(m, ce, 37)
	a = m.M
	v = ih
	goto ag
aj:
	*(*uint16)(unsafe.Add(a, uint32(ae)+6)) = uint16(cq)
	goto ak
al:
	iy = Fn3718(m, cs, 37)
	a = m.M
	w = iy
	goto am
ap:
	*(*uint16)(unsafe.Add(a, uint32(ai)+6)) = uint16(cE)
	goto aq
ar:
	iP = Fn3718(m, cG, 37)
	a = m.M
	x = iP
	goto as
av:
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(cR)
	goto aw
ax:
	i6 = Fn3718(m, cT, 37)
	a = m.M
	y = i6
	goto ay
aB:
	*(*uint16)(unsafe.Add(a, uint32(aq)+6)) = uint16(c5)
	goto aC
aD:
	jn = Fn3718(m, c7, 37)
	a = m.M
	z = jn
	goto aE
d:
	Fn3716(m, 42, 205512)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fn
	fo = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fo
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fn
	ms = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = mt
	Fn1542(m, b+4880, b+848, b+832, b+816, 0)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	dn = 0
	do = Fn3696(m, dn, 6)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = do + jU
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(dp))) = e + 1390
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(do)
	fp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fp
	fq = 4685313989947686912
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fq
	fr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fr
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mw
	Fn1883(m, b+4880, b+800, b+784, b+768)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	dq = 0
	dr = Fn3696(m, dq, 6)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = dr + jW
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ds))) = e + 1391
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(dr)
	fs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fs
	ft = 4680682022337773568
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ft
	fu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fu
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = mz
	Fn1883(m, b+4880, b+752, b+736, b+720)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	dt = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+304)) = uint8(dt)
	*(*float64)(unsafe.Add(a, uint32(d)+296)) = gk
	Fn3745(m, c)
	a = m.M
	jY = 0
	du = Fn3696(m, jY, dt)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = du + jZ
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dv))) = e + 1392
	dw = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+288)) = uint8(dw)
	*(*float64)(unsafe.Add(a, uint32(d)+280)) = base.F64_convert_i32_u(du)
	Fn3745(m, c)
	a = m.M
	mA = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = mA
	j0 = 0
	mB = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = mB
	dx = Fn3696(m, j0, dw)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = dx + j1
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dy))) = e + 1393
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(dx)
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+2824))
	if j2 == 0 {
		goto aR
	}
	mC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = mF
	Fn1570(m, b+4880, b+704, 205776, b+688, 1471112, 1)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mH
	j4 = 31
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz<<1)+uint32(_consts[5]))))
	aO = dz * 12
	au = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	if uint32(j5) <= uint32(au) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6]))) = au + dA
	j6 = *(*int32)(unsafe.Add(a, _consts[8]))
	j7 = 72
	*(*uint8)(unsafe.Add(a, uint32(j6+int32(uint32(au)>>4)))) = uint8(j7)
	f = au
aT:
	dB = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = j9 + f
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = dB
	dC = 0
	dD = Fn3696(m, dC, 6)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = dD + ka
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE))) = e + 1394
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(dD)
	fv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fv
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mI
	dF = 0
	Fn3793(m, f, dF, b+672)
	a = m.M
	dG = Fn3696(m, dF, 6)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, _consts[1]))
	dH = dG + kb
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dH))) = e + 1395
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(dG)
	fw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fw
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mJ
	Fn3793(m, f, 1, b+656)
	a = m.M
	kc = 0
	dI = Fn3696(m, kc, 6)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = dI + kd
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dJ))) = e + 1397
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(dI)
	fx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fx
	mK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mK
	Fn3793(m, f, 2, b+640)
	a = m.M
	ke = 0
	dK = Fn3696(m, ke, 6)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, _consts[1]))
	dL = dK + kf
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dL))) = e + 1398
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(dK)
	fy = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fy
	mL = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mL
	Fn3793(m, f, 3, b+624)
	a = m.M
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mN
	Fn3828(m, b+4880, b+608, 93960, 1471616)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fz
	Fn3793(m, f, 4, b+592)
	a = m.M
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mP
	Fn3828(m, b+4880, b+576, 93504, 1471688)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fB
	Fn3793(m, f, 5, b+560)
	a = m.M
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mR
	Fn3828(m, b+4880, b+544, 93824, 1471760)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fD
	Fn3793(m, f, 6, b+528)
	a = m.M
	mS = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mT
	Fn3828(m, b+2656, b+512, 93312, 1471832)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mV
	Fn3793(m, f, 7, b+496)
	a = m.M
	mW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mX
	Fn3828(m, b+2640, b+480, 90744, 1471904)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mZ
	Fn3793(m, f, 8, b+464)
	a = m.M
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = m1
	Fn3828(m, b+2624, b+448, 93648, 1471976)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = m3
	Fn3793(m, f, 9, b+432)
	a = m.M
	km = 0
	dM = Fn3696(m, km, 6)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = dM + kn
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dN))) = e + 1399
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(dM)
	fF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fF
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = m4
	Fn3793(m, f, 10, b+416)
	a = m.M
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	Fn3793(m, f, 11, b+400)
	a = m.M
	dO = 0
	dP = Fn3696(m, dO, 6)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, _consts[1]))
	dQ = dP + ko
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(dQ))) = e + 1400
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(dP)
	fG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fG
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = m5
	Fn3793(m, f, 12, b+384)
	a = m.M
	dR = 0
	dS = Fn3696(m, dR, 6)
	a = m.M
	kp = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = dS + kp
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(dT))) = e + 1402
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(dS)
	fH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fH
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = m6
	Fn3793(m, f, 13, b+368)
	a = m.M
	dU = 0
	dV = Fn3696(m, dU, 6)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = dV + kq
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(dW))) = e + 1403
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(dV)
	fI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fI
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = m7
	Fn3793(m, f, 14, b+352)
	a = m.M
	kr = 0
	dX = Fn3696(m, kr, 6)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = dX + ks
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(dY))) = e + 1404
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(dX)
	fJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fJ
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = m8
	Fn3793(m, f, 15, b+336)
	a = m.M
	kt = 0
	dZ = Fn3696(m, kt, 6)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = dZ + ku
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d0))) = e + 1405
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(dZ)
	fK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fK
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = m9
	Fn3793(m, f, 16, b+320)
	a = m.M
	kv = 0
	d1 = Fn3696(m, kv, 6)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = d1 + kw
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d2))) = e + 1406
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(d1)
	fL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fL
	na = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = na
	Fn3793(m, f, 17, b+304)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	Fn3793(m, f, 18, b+288)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	Fn3793(m, f, 19, b+272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	Fn3793(m, f, 20, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	Fn3793(m, f, 21, b+240)
	a = m.M
	kx = 0
	d3 = Fn3696(m, kx, 6)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, _consts[1]))
	d4 = d3 + ky
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d4))) = e + 1407
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(d3)
	fM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fM
	nb = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nb
	Fn3793(m, f, 22, b+224)
	a = m.M
	nc = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nd
	Fn3828(m, b+2608, b+208, 93264, 1472480)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nf
	Fn3793(m, f, 23, b+192)
	a = m.M
	d5 = 0
	d6 = Fn3696(m, d5, 6)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = d6 + kA
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(d7))) = e + 1408
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(d6)
	fN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fN
	ng = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ng
	Fn3793(m, f, 24, b+176)
	a = m.M
	d8 = 0
	d9 = Fn3696(m, d8, 6)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, _consts[1]))
	ea = d9 + kB
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(ea))) = e + 1409
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(d9)
	fO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fO
	nh = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nh
	Fn3793(m, f, 25, b+160)
	a = m.M
	kC = 0
	eb = Fn3696(m, kC, 6)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = eb + kD
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ec))) = e + 1410
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(eb)
	fP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fP
	ni = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ni
	Fn3793(m, f, 26, b+144)
	a = m.M
	kE = 0
	ed = Fn3696(m, kE, 6)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, _consts[1]))
	ee = ed + kF
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ee))) = e + 1411
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(ed)
	fQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fQ
	nj = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nj
	Fn3793(m, f, 27, b+128)
	a = m.M
	kG = 0
	ef = Fn3696(m, kG, 6)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, _consts[1]))
	eg = ef + kH
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eg))) = e + 1412
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(ef)
	fR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fR
	nk = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nk
	Fn3793(m, f, 28, b+112)
	a = m.M
	kI = 0
	eh = Fn3696(m, kI, 6)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = eh + kJ
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ei))) = e + 1413
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(eh)
	fS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fS
	nl = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nl
	Fn3793(m, f, 29, b+96)
	a = m.M
	ej = 0
	ek = Fn3696(m, ej, 6)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, _consts[1]))
	el = ek + kK
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(el))) = e + 1414
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(ek)
	fT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fT
	nm = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nm
	Fn3793(m, f, 30, b+80)
	a = m.M
	kL = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(kL)
	gs = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(d)+376)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = gs
	Fn3745(m, c)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, _consts[17]))
	if kM == 0 {
		goto aU
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = no
	np = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = np
	nq = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nq
	Fn1570(m, b+4880, b+64, 205848, b+48, 1472912, 1)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ns
	Fn1522(m, b+4880, 2)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aP
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nt
	nO = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(d)+344)) = nO
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto aV
	}
	Fn3745(m, c)
	a = m.M
aV:
	kO = 0
	em = Fn3696(m, kO, 6)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, _consts[1]))
	en = em + kP
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(en))) = e + 1415
	eo = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+336)) = uint8(eo)
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = base.F64_convert_i32_u(em)
	Fn3745(m, c)
	a = m.M
	nu = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nv
	kQ = 0
	ep = Fn3696(m, kQ, eo)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, _consts[1]))
	eq = ep + kR
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eq))) = e + 1416
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(ep)
	fU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fU
	nw = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nw
	nP = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	Fn3793(m, base.I32_trunc_sat_f64_u(nP), 21, b+32)
	a = m.M
	nx = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nA
	kS = 0
	er = Fn3696(m, kS, 6)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, _consts[1]))
	es = er + kT
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(es))) = e + 1417
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(er)
	fV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fV
	nB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nB
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	Fn3793(m, base.I32_trunc_sat_f64_u(nQ), 11, b+16)
	a = m.M
	nC = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = nF
	kU = 0
	et = Fn3696(m, kU, 6)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, _consts[1]))
	eu = et + kV
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(eu))) = e + 1418
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(et)
	fW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	nG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b))) = nG
	nR = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	Fn3793(m, base.I32_trunc_sat_f64_u(nR), 18, b)
	a = m.M
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	*(*int64)(unsafe.Add(a, uint32(l0))) = fX
	m.G0 = b + 6928
	return
c:
	ff = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ff
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fg
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ff
	Fn1797(m, b+4880, b+880, b+864)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto t
aL:
	if fe == 0 {
		goto c
	}
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = l5
	jE = Fn3702(m, b+1040)
	a = m.M
	if jE != 0 {
		goto p
	}
	goto c
aM:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	nN = *(*float64)(unsafe.Add(a, uint32(aM)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL+base.I32_trunc_sat_f64_u(nN))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+uint32(_consts[9]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(jN)>>4) & 1)
	goto q
aN:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto q
aP:
	jK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	A = *(*int64)(unsafe.Add(a, uint32(dk+jK)))
	if A == 0 {
		fi = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = fi
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = fi
		goto b
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = A
		goto b
	}
	if A&4398046511104 != 0 {
		Fn3697(m, i+32, A)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto b
r:
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = md
	Fn3828(m, b+2688, b+992, 376, 1470176)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mf
	dl = b + 2208
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = 2
	dm = *(*int32)(unsafe.Add(a, uint32(b+976)+8))
	*(*float64)(unsafe.Add(a, uint32(dl))) = base.F64_convert_i32_u(base.B2i32(5 < dm) & base.B2i32(dm&-129 != 67))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(fm+-1) {
		goto aW
	}
	gq = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	gr = float64(0)
	if base.F64_gt(gq, gr)|base.F64_lt(gq, gr) == 1 {
		goto u
	}
	goto d
aQ:
	if fl == 0 {
		goto s
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mb
	jO = Fn3702(m, b+1008)
	a = m.M
	if jO == 0 {
		goto s
	}
	goto r
u:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ml
	Fn1797(m, b+4880, b+944, b+928)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = mp
	Fn1797(m, b+4880, b+912, b+896)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto t
aW:
	if fm == 0 {
		goto d
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mh
	jQ = Fn3702(m, b+960)
	a = m.M
	if jQ == 0 {
		goto d
	}
	goto u
aU:
	Fn3716(m, 42, 85048)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn3716(m, 42, 85048)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	j8 = Fn3718(m, dA, 72)
	a = m.M
	f = j8
	goto aT
}
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, wR, wS, b, c, aB, fr, d, wT, bI, jf, wU, wV, jg, fs, wW int32
	var jh, t, wX, ji, dB, ft, aC, wY, wZ, w0, w1, w2, w3, w4, bJ, jj int32
	var fu, w5, jk, jl, w6, w7, w8, jm, jn, jo, jp, fv, w9, jq, u, xa int32
	var jr, dC, fw, aD, xb, xc, xd, xe, xf, xg, xh, bK, js, fx, xi, jt int32
	var ju, xj, xk, xl, xm, jv, xn, xo, jw, fy, xp, jx, v, xq, jy, dD int32
	var fz, aE, xr, xs, xt, xu, xv, xw, xx, bL, jz, fA, xy, jA, jB, xz int32
	var xA, xB, xC, jC, jD, jE, fB, xD, jF, w, xE, jG, dE, fC, aF, xF int32
	var xG, xH, xI, xJ, xK, xL, bM, jH, fD, xM, jI, jJ, xN, xO, jK, jL int32
	var xP, xQ, jM, fE, xR, jN, x, xS, jO, dF, fF, aG, xT, xU, xV, xW int32
	var xX, xY, xZ, bN, jP, fG, x0, jQ, jR, x1, x2, x3, x4, jS, jT, jU int32
	var fH, x5, jV, y, x6, jW, dG, fI, aH, x7, x8, x9, ya, yb, yc, yd int32
	var bO, jX, fJ, ye, jY, jZ, yf, yg, yh, yi, fK, dH, dI, j0, yj, yk int32
	var j1, fL, yl, j2, z, ym, j3, dJ, fM, aI, yn, yo, yp, yq, yr, ys int32
	var yt, bP, j4, fN, yu, j5, j6, yv, yw, yx, yy, yz, dK, j7, fO, j8 int32
	var yA, yB, j9, ka, yC, kb, kc, yD, yE, yF, kd, fP, ke, yG, yH, yI int32
	var kf, yJ, yK, yL, kg, fQ, kh, ki, yM, kj, yN, yO, yP, kk, fR, kl int32
	var km, yQ, dL, kn, yR, ko, yS, yT, kp, fS, yU, kq, A, yV, kr, dM int32
	var fT, aJ, yW, yX, yY, yZ, y0, y1, y2, bQ, ks, fU, y3, kt, ku, y4 int32
	var y5, y6, y7, kv, fV, kw, kx, fW, y8, ky, B, y9, kz, dN, fX, aK int32
	var za, zb, zc, zd, ze, zf, zg, bR, kA, fY, zh, kB, kC, zi, zj, dO int32
	var zk, dP, kD, kE, kF, kG, zl, bS, kH, kI, kJ, kK, zm, kL, zn, kM int32
	var fZ, zo, kN, f0, kO, zp, zq, kP, f1, zr, kQ, C, zs, kR, dQ, f2 int32
	var aL, zt, zu, zv, zw, zx, zy, zz, bT, kS, f3, zA, kT, kU, zB, zC int32
	var zD, zE, zF, kV, zG, zH, kW, f4, zI, kX, D, zJ, kY, dR, f5, aM int32
	var zK, zL, zM, zN, zO, zP, zQ, bU, kZ, f6, zR, k0, k1, zS, zT, zU int32
	var zV, zW, k2, k3, k4, k5, k6, zX, zY, k7, f7, zZ, k8, E, z0, k9 int32
	var dS, f8, aN, z1, z2, z3, z4, z5, z6, z7, bV, la, f9, z8, lb, lc int32
	var z9, Aa, Ab, Ac, dT, Ad, ld, le, aO, ga, Ae, Af, Ag, lf, Ah, lg int32
	var Ai, Aj, lh, Ak, li, gb, Al, lj, F, Am, lk, dU, gc, aP, An, Ao int32
	var Ap, Aq, Ar, As, At, bW, ll, gd, Au, lm, ln, Av, Aw, Ax, lo, Ay int32
	var Az, aQ, ge, lp, lq, lr, ls, AA, AB, lt, gf, AC, lu, G, AD, lv int32
	var dV, gg, aR, AE, AF, AG, AH, AI, AJ, AK, bX, lw, gh, AL, lx, ly int32
	var AM, AN, lz, AO, bY, lA, aS, AP, AQ, AR, lB, AS, lC, lD, lE, lF int32
	var AT, AU, lG, gi, AV, lH, H, AW, lI, dW, gj, aT, AX, AY, AZ, A0 int32
	var A1, A2, A3, bZ, lJ, gk, A4, lK, lL, A5, A6, lM, lN, A7, lO, gl int32
	var A8, A9, lP, Ba, Bb, lQ, gm, Bc, lR, I, Bd, lS, dX, gn, aU, Be int32
	var Bf, Bg, Bh, Bi, Bj, Bk, b0, lT, gp, Bl, lU, lV, Bm, Bn, Bo, lW int32
	var Bp, lX, lY, lZ, gq, Bq, l3, J, Br, l4, dY, gr, aV, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, b1, l5, gs, Bz, l6, l7, BA, BB, l8, l9, ma, BC int32
	var BD, mb, gt, BE, mc, K, BF, md, dZ, gu, aW, BG, BH, BI, BJ, BK int32
	var BL, BM, b2, me, gv, BN, mf, mg, BO, BP, BQ, BR, mh, mi, mj, gw int32
	var BS, mk, L, BT, ml, d0, gx, aX, BU, BV, BW, BX, BY, BZ, B0, b3 int32
	var mm, gy, B1, mn, mo, B2, B3, mp, mq, B4, mr, gz, B5, ms, N, B6 int32
	var mt, d1, gA, aY, B7, B8, B9, Ca, Cb, Cc, Cd, b4, mu, gB, Ce, mv int32
	var mw, Cf, Cg, Ch, Ci, mx, Cj, my, Ck, Cl, mz, gC, Cm, mA, O, Cn int32
	var mB, d2, gD, aZ, Co, Cp, Cq, Cr, Cs, Ct, Cu, b5, mC, gE, Cv, mD int32
	var mE, Cw, Cx, Cy, Cz, mF, mG, mH, gF, CA, mI, P, CB, mJ, d3, gG int32
	var a0, CC, CD, CE, CF, CG, CH, CI, b6, mK, gH, CJ, mL, mM, CK, CL int32
	var mN, mO, CM, mP, gI, CN, mQ, Q, CO, mR, d4, gJ, a1, CP, CQ, CR int32
	var CS, CT, CU, CV, b7, mS, gK, CW, mT, mU, CX, CY, CZ, mV, C0, C1 int32
	var mW, C2, mX, C3, mY, mZ, d5, m0, C4, C5, m1, gL, C6, m2, R, C7 int32
	var m3, d6, gM, a2, C8, C9, Da, Db, Dc, Dd, De, b8, m4, gN, Df, m5 int32
	var m6, Dg, Dh, Di, Dj, m7, m8, m9, gO, Dk, na, S, Dl, nb, d7, gP int32
	var a3, Dm, Dn, Do, Dp, Dq, Dr, Ds, b9, nc, gQ, Dt, nd, ne, Du, Dv int32
	var Dw, nf, Dx, ng, nh, ni, gR, Dy, nj, T, Dz, nk, d8, gS, a4, DA int32
	var DB, DC, DD, DE, DF, DG, ca, nl, gT, DH, nm, nn, DI, DJ, DK, gU int32
	var no, DL, np, d9, nq, DM, nr, gV, DN, ns, U, DO, nt, ea, gW, a5 int32
	var DP, DQ, DR, DS, DT, DU, DV, cb, nu, gX, DW, nv, nw, DX, DY, DZ int32
	var D0, nx, D1, ny, D2, D3, nz, gY, D4, nA, V, D5, nB, eb, gZ, a6 int32
	var D6, D7, D8, D9, Ea, Eb, Ec, cc, nC, g0, Ed, nD, nE, Ee, Ef, Eg int32
	var Eh, Ei, nF, nG, ec, Ej, Ek, El, Em, nH, En, nI, nJ, cd, ed, nK int32
	var ee, g1, nL, g2, Eo, nM, Ep, nN, nO, ef, nP, Eq, Er, nQ, g3, Es int32
	var nR, W, Et, nS, eg, g4, a7, Eu, Ev, Ew, Ex, Ey, Ez, EA, ce, nT int32
	var g5, EB, nU, nV, EC, ED, EE, EF, g6, nW, nX, g7, EG, nY, X, EH int32
	var nZ, eh, g8, a8, EI, EJ, EK, EL, EM, EN, EO, cf, n0, g9, EP, n1 int32
	var n2, EQ, ER, ES, ET, n3, n4, ei, n5, EU, n6, ha, EV, n7, Y, EW int32
	var n8, ej, hb, a9, EX, EY, EZ, E0, E1, E2, E3, cg, n9, hc, E4, oa int32
	var ob, E5, E6, E7, E8, E9, oc, Fa, Fb, od, hd, Fc, oe, Z, Fd, of int32
	var ek, he, ba, Fe, Ff, Fg, Fh, Fi, Fj, Fk, ch, og, hf, Fl, oh, oi int32
	var Fm, Fn, Fo, Fp, Fq, oj, el, ok, Fr, ol, hg, Fs, om, aa, Ft, on int32
	var em, hh, bb, Fu, Fv, Fw, Fx, Fy, Fz, FA, ci, oo, hi, FB, op, oq int32
	var FC, FD, FE, FF, or, os, en, FG, FH, FI, ot, ou, FJ, ov, ow, eo int32
	var FK, FL, FM, ox, hj, FN, oy, oz, oA, hk, cj, oB, oC, ep, eq, hl int32
	var hm, oD, hn, ck, oE, oF, er, FO, FP, FQ, ho, oG, oH, oI, oJ, oK int32
	var oL, oM, FR, oN, oO, FS, es, hp, bc, oP, FT, FU, oQ, ab, et, k int32
	var o, hq, oR, eu, FV, FW, oS, FX, oT, oU, FY, FZ, oV, ev, oW, F0 int32
	var F1, F2, oX, hr, oY, F3, F4, F5, oZ, F6, F7, o0, hs, o1, F8, F9 int32
	var Ga, o2, Gb, Gc, o3, ht, o4, o5, Gd, o6, o7, o8, o9, Ge, Gf, pa int32
	var hu, pb, pc, Gg, pd, Gh, Gi, pe, hv, pf, pg, Gj, ph, pi, Gk, Gl int32
	var Gm, pj, hw, pk, Gn, Go, Gp, pl, Gq, pm, Gr, Gs, Gt, pn, hx, po int32
	var Gu, Gv, Gw, pp, Gx, Gy, Gz, pq, hy, pr, GA, GB, GC, ps, GD, GE int32
	var GF, pt, hz, pu, GG, GH, GI, ew, pv, GJ, GK, pw, hA, GL, px, ac int32
	var GM, py, ex, hB, bd, GN, GO, GP, GQ, GR, GS, GT, cl, pz, hC, GU int32
	var pA, pB, GV, GW, GX, pC, pD, pE, hD, GY, pF, ad, GZ, pG, ey, hE int32
	var be, G1, G2, G3, G4, G5, G6, G7, cm, pH, hF, G8, pI, pJ, G9, Ha int32
	var pK, pL, pM, pN, pO, Hb, Hc, pP, hG, Hd, pQ, ae, He, pR, ez, hH int32
	var bf, Hf, Hg, Hh, Hi, Hj, Hk, Hl, cn, pS, hI, Hm, pT, pU, Hn, Ho int32
	var pV, hJ, pW, Hp, Hq, Hr, pX, hK, pY, pZ, Hs, Ht, p0, hL, hM, p1 int32
	var Hu, p2, Hv, Hw, p3, hN, Hx, p4, af, Hy, p5, eA, hO, bg, Hz, HA int32
	var HB, HC, HD, HE, HF, co, p6, hP, HG, p7, p8, HH, HI, eB, HJ, eC int32
	var p9, qa, qb, qc, HK, cp, qd, qe, qf, qg, HL, qh, HM, qi, hQ, HN int32
	var qj, hR, HO, eD, qk, HP, ql, qm, l, eE, HQ, eF, q, eG, HR, qn int32
	var HS, HT, HU, qo, qp, hS, hT, qq, eH, qr, HV, qs, hU, qt, HW, qu int32
	var qv, hV, qw, qx, qy, HX, HY, qz, qA, qB, bh, r, qC, HZ, H0, H1 int32
	var qD, hW, qE, H2, H3, H4, qF, H5, H6, H7, qG, hX, qH, H8, H9, Ia int32
	var qI, Ib, Ic, qJ, e, Id, hY, qK, qL, Ie, If, Ig, qM, Ih, Ii, qN int32
	var f, Ij, hZ, qO, qP, Ik, Il, Im, qQ, In, Io, h0, Ip, qR, h1, Iq int32
	var Ir, Is, qS, It, Iu, Iv, qT, h2, qU, Iw, Ix, Iy, qV, qW, Iz, IA int32
	var qX, h3, qY, qZ, IB, q0, IC, ID, IE, q1, h4, q2, q3, IF, IG, IH int32
	var II, h5, IJ, eI, p, IK, q4, IL, q5, q6, ag, q7, IM, IN, q8, h6 int32
	var IO, q9, ah, IP, ra, eJ, h7, bi, IQ, IR, IS, IT, IU, IV, IW, cq int32
	var rb, h8, IX, rc, rd, IY, IZ, I0, I1, re, rf, rg, h9, I2, rh, ai int32
	var I3, ri, eK, ia, bj, I4, I5, I6, I7, I8, I9, Ja, cr, rj, ib, Jb int32
	var rk, rl, Jc, Jd, rm, rn, ro, eL, Je, Jf, Jg, rp, Jh, Ji, rq, ic int32
	var Jj, rr, aj, Jk, rs, eM, id, bk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, cs int32
	var rt, ie, Js, ru, rv, Jt, Ju, Jv, Jw, rw, rx, ry, ig, Jx, rz, ak int32
	var Jy, rA, eN, ih, bl, Jz, JA, JB, JC, JD, JE, JF, ct, rB, ii, JG int32
	var rC, rD, JH, JI, rE, rF, JJ, rG, ij, JK, rH, al, JL, rI, eO, ik int32
	var bm, JM, JN, JO, JP, JQ, JR, JS, cu, rJ, il, JT, rK, rL, JU, JV int32
	var JW, rM, JX, rN, rO, rP, im, JY, rQ, am, JZ, rR, eP, in, bn, J0 int32
	var J1, J2, J3, J4, J5, J6, cv, rS, io, J7, rT, rU, J8, J9, rV, rW int32
	var rX, rY, rZ, r0, r1, Ka, Kb, r2, ip, Kc, r3, an, Kd, r4, eQ, iq int32
	var bo, Ke, Kf, Kg, Kh, Ki, Kj, Kk, cw, r5, ir, Kl, r6, r7, Km, Kn int32
	var r8, r9, eR, sa, Ko, sb, is, Kp, sc, ao, Kq, sd, eS, it, bp, Kr int32
	var Ks, Kt, Ku, Kv, Kw, Kx, cx, se, iu, Ky, sf, sg, Kz, KA, KB, KC int32
	var KD, sh, KE, KF, KG, si, iv, sj, KH, KI, KJ, sk, KK, KL, sl, iw int32
	var sm, sn, KM, so, KN, KO, KP, sp, ix, sq, KQ, KR, KS, sr, KT, KU int32
	var ss, g, KV, iy, st, su, KW, KX, KY, sv, KZ, K0, K1, sw, iz, sx int32
	var K2, K3, K4, sy, K5, K6, sz, iA, sA, sB, K7, sC, K8, K9, sD, h int32
	var La, iB, sE, sF, Lb, Lc, Ld, sG, Le, Lf, sH, iC, Lg, sI, ap, Lh int32
	var sJ, eT, iD, bq, Li, Lj, Lk, Ll, Lm, Ln, Lo, cy, sK, iE, Lp, sL int32
	var sM, Lq, Lr, Ls, Lt, sN, sO, sP, iF, Lu, sQ, aq, Lv, sR, eU, iG int32
	var br, Lw, Lx, Ly, Lz, LA, LB, LC, cz, sS, iH, LD, sT, sU, LE, LF int32
	var sV, sW, sX, LG, sY, iI, LH, sZ, ar, LI, s0, eV, iJ, bs, LJ, LK int32
	var LL, LM, LN, LO, LP, cA, s1, iK, LQ, s2, s3, LR, LS, s4, LT, LU int32
	var s5, LV, LW, s6, iL, LX, s7, as, LY, s8, eW, iM, bt, LZ, L0, L4 int32
	var Ma, Mb, Mc, Md, cB, s9, iN, Me, ta, tb, Mf, Mg, Mh, Mi, tc, td int32
	var te, iO, Mj, tf, at, Mk, tg, eX, iP, bu, Ml, Mm, Mn, Mo, Mp, Mq int32
	var Mr, cC, th, iQ, Ms, ti, tj, Mt, Mu, tk, tl, Mv, tm, iR, Mw, tn int32
	var au, Mx, to, eY, iS, bv, My, Mz, MA, MB, MC, MD, ME, cD, tp, iT int32
	var MF, tq, tr, MG, MH, MI, MJ, ts, tt, tu, iU, MK, tv, av, ML, tw int32
	var eZ, iV, bw, MM, MN, MO, MP, MQ, MR, MS, cE, tx, iW, MT, ty, tz int32
	var MU, MV, tA, tB, tC, MW, tD, iX, MX, tE, aw, MY, tF, e0, iY, bx int32
	var MZ, M0, M1, M2, M3, M4, M5, cF, tG, iZ, M6, tH, tI, M7, M8, tJ int32
	var tK, tL, M9, tM, e1, tN, Na, tO, i0, Nb, tP, ax, Nc, tQ, e2, i1 int32
	var by, Nd, Ne, Nf, Ng, Nh, Ni, Nj, cG, tR, i2, Nk, tS, tT, Nl, Nm int32
	var Nn, No, tU, Np, Nq, Nr, tV, i3, tW, Ns, Nt, Nu, tX, Nv, Nw, tY int32
	var i4, tZ, t0, Nx, t1, t2, Ny, Nz, t3, i, NA, i5, t4, t5, NB, NC int32
	var ND, t6, t7, e3, NE, NF, NG, NH, NI int32
	var s, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, e4, uk, ul int64
	var e5, NJ, NK, um, bz, un, NL, NM, NN, uo, up, bA, uq, NO, NP, NQ int64
	var ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, e6, NR int64
	var NS, uF, uG, uH, NT, e7, NU, NV, NW, NX, uI, uJ, uK, uL, uM, uN int64
	var e8, NY, NZ, uO, uP, e9, N0, N1, uQ, uR, N2, fa, N3, N4, N5, N6 int64
	var uS, N7, fb, N8, N9, Oa, Ob, uT, uU, uV, uW, uX, uY, uZ, u0, u1 int64
	var u2, u3, u4, u5, u6, fc, u7, u8, u9, va, fd, Oc, Od, vb, fe, Oe int64
	var Of, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, Og, ff, Oh, Oi, Oj int64
	var Ok, vm, vn, vo, vp, vq, fg, Ol, Om, vr, vs, vt, vu, fh, On, Oo int64
	var vv, vw, vx, fi, Op, Oq, vy, vz, vA, vB, vC, vD, vE, vF, vG, fj int64
	var Or, Os, vH, vI, vJ, fk, Ot, Ou, vK, vL, Ov, fl, Ow, Ox, Oy, Oz int64
	var vM, vN, vO int64
	var OA, cH, vP, OB, cI, vQ, OC, cJ, vR, OD, cK, vS, OE, cL, vT, OF float64
	var cM, vU, OG, cN, vV, OH, OI, OJ, OK, OL, OM, ON, OO, cO, vW, OP float64
	var cP, vX, OQ, OR, i6, OS, vY, vZ, cQ, v0, OT, cR, v1, OU, v2, bB float64
	var cS, v3, OV, OW, i7, i8, OX, bC, OY, cT, v4, OZ, i9, cU, v5, O0 float64
	var fm, ja, O1, n, cV, v6, O2, v7, cW, v8, O3, cX, v9, O4, cY, wa float64
	var O5, cZ, wb, O6, c0, wc, O7, O8, c1, wd, O9, c2, we, Pa, c3, wf float64
	var Pb, Pc, bD, c4, wg, Pd, c5, wh, Pe, c6, wi, Pf, Pg, fn, c7, wj float64
	var Ph, Pi, c8, wk, Pj, Pk, Pl, bE, Pm, wl, Pn, Po, bF, c9, wm, Pp float64
	var da, wn, Pq, Pr, fo, db, wo, Ps, dc, wp, Pt, Pu, dd, wq, Pv, Pw float64
	var Px, fp, Py, Pz, PA, PB, PC, PD, PE, PF, ay, PG, PH, PI, PJ, PK float64
	var PL, PM, de, wr, PN, df, ws, PO, az, dg, wt, PP, PQ, PR, PS, PT float64
	var dh, wu, PU, PV, jb, PW, wv, ww, PX, bG, PY, PZ, P0, di, P1, P2 float64
	var P3, P4, P5, P6, P7, P8, P9, Qa, Qb, dj, wx, jc, fq, Qc, bH, dk float64
	var wy, Qd, dl, wz, Qe, Qf, jd, dm, wA, Qg, dn, wB, Qh, do, wC, Qi float64
	var dp, wD, Qj, wE, wF, aA, dq, wG, Qk, Ql, dr, wH, Qm, Qn, Qo, Qp float64
	var Qq, Qr, Qs, Qt, Qu, Qv, ds, wI, Qw, dt, wJ, Qx, du, wK, Qy, dv float64
	var wL, Qz, dw, wM, QA, dx, wN, QB, dy, wO, QC, dz, wP, QD, QE, dA float64
	var wQ, QF, QG, QH, QI, QJ, QK, je float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wR, wU, w6, w7, xj, xk, xn, xz, xA, xN, xO, xP, x1, x2, yf, yg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yj, yv, yw, yE, yJ, yN, yS, y4, y5, zi, zj, zp, zB, zC, zG, zS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zT, zX, z9, Aa, Ai, Av, Aw, Ay, AA, AM, AT, A5, A6, Ba, Bm, Bn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bp, BA, BB, BC, BO, BP, B2, B3, Cf, Cg, Ck, Cw, Cx, CK, CL, CX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CY, C4, Dg, Dh, Du, Dv, DI, DJ, DX, D2, Ee, Ef, Eq, EC, ED, EQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ER, E5, Fa, Fm, Fn, FC, F1, F6, Gb, Ge, Gh, Gl, Gs, Gy, GE, GJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GV, GW, G9, Ha, Hb, Hn, Hp, Ht, Hv, HH, HI, HQ, H0, H5, In, Iu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Iz, ID, II, IJ, IM, IY, IZ, Jc, Jd, Jh, Jt, Ju, JH, JI, JU, JV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J8, J9, Ka, Km, Kn, Kz, KF, KK, KN, K0, K5, Le, Lq, Lr, LE, LF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LR, LS, LV, Mf, Mg, Mt, Mu, MG, MH, MU, MV, M7, M8, M9, Nl, Nq
	_ = Nv
	j = l2
	wR = 0
	s = 0
	wS = m.G0
	b = wS - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = c + l1*24
	OA = *(*float64)(unsafe.Add(a, _consts[65]))
	fr = base.I32_trunc_sat_f64_u(OA)
	d = aB + fr
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch wT {
	case 0:
		goto a
	case 1:
		goto cy
	case 2:
		goto cz
	case 3:
		goto cA
	case 4:
		goto cB
	case 5:
		goto cC
	case 6:
		goto cD
	case 7:
		goto cE
	case 8:
		goto cF
	case 9:
		goto cG
	default:
	}
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hp = c + es*24
	bc = hp + fr
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch oP + -1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		ab = oP
		goto i
	default:
	}
	ab = 0
i:
	et = FS & 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab == 0 {
		goto h
	}
	if et == 0 {
		goto h
	}
	if 65534 < k {
		goto h
	}
	if 65534 < o {
		goto h
	}
	if ab != 2 {
		goto cJ
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	switch oR + -1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
e:
	pl = 0
	PJ = *(*float64)(unsafe.Add(a, _consts[66]))
	Gq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PJ)+(oR+hq)<<3+-4)))
	if 255 < Gq {
		goto cM
	}
	pm = b + 848
	Gr = 8
	Gs = 0
	Gt = m.G0
	pn = 16
	hx = Gt - pn
	m.G0 = hx
	po = 1
	Fn1609(m, hx, po)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, _consts[1]))
	PK = *(*float64)(unsafe.Add(a, _consts[67]))
	Gv = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(Gu+base.I32_trunc_sat_f64_u(PK)+Gv))) = uint8(Gr)
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(pm))) = uZ
	*(*int64)(unsafe.Add(a, uint32(pm)+8)) = uZ
	Gw = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Gw + po
	m.G0 = hx + pn
	ew = pl
j:
	pv = b + 848
	GJ = 0
	GK = *(*int32)(unsafe.Add(a, _consts[68]))
	pw = GK + 1
	hA = *(*int32)(unsafe.Add(a, _consts[69]))
	if pw <= hA {
		goto cN
	}
	if hA != 0 {
		goto cO
	}
	de = float64(4096)
cP:
	if base.F64_gt(de, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(de, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	px = base.I32_trunc_sat_f64_s(de)
cQ:
	ac = px
cR:
	if ac < pw {
		ac = ac << 1
		goto cR
	}
	if uint32(ac) < 8193 {
		goto cS
	}
	GM = Fn3718(m, ac, 0)
	a = m.M
	cl = GM
k:
	pz = 2147483647
	if uint32(cl) < uint32(pz) {
		goto cT
	}
	hC = pz
cU:
	wr = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wr, float64(0)) != 0 {
		goto ap
	}
	GU = 0
	pA = *(*int32)(unsafe.Add(a, _consts[68]))
	if pA == GU {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, pB+hC, pB+base.I32_trunc_sat_f64_u(wr), pA)
ap:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	GV = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(hC)
	*(*int32)(unsafe.Add(a, _consts[69])) = ac
cN:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(pv)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(pv))) = u2
	GW = 0
	PN = *(*float64)(unsafe.Add(a, _consts[67]))
	GX = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PN)+GX))) = uint8(j)
	pC = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = pC + 1
	pD = b + 848
	pE = pC + 3
	hD = *(*int32)(unsafe.Add(a, _consts[69]))
	if pE <= hD {
		goto cV
	}
	if hD != 0 {
		goto cW
	}
	df = float64(4096)
cX:
	if base.F64_gt(df, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(df, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	pF = base.I32_trunc_sat_f64_s(df)
cY:
	ad = pF
cZ:
	if ad < pE {
		ad = ad << 1
		goto cZ
	}
	if uint32(ad) < 8193 {
		goto c0
	}
	GZ = Fn3718(m, ad, 0)
	a = m.M
	cm = GZ
l:
	pH = 2147483647
	if uint32(cm) < uint32(pH) {
		goto c1
	}
	hF = pH
c2:
	ws = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(ws, float64(0)) != 0 {
		goto ar
	}
	G8 = 0
	pI = *(*int32)(unsafe.Add(a, _consts[68]))
	if pI == G8 {
		goto ar
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, pJ+hF, pJ+base.I32_trunc_sat_f64_u(ws), pI)
ar:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	G9 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(hF)
	*(*int32)(unsafe.Add(a, _consts[69])) = ad
cV:
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(pD)+8)) = u3
	*(*int64)(unsafe.Add(a, uint32(pD))) = u3
	Ha = 0
	pK = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = pK + 2
	PO = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(pK+(c+base.I32_trunc_sat_f64_u(PO))))) = uint16(o)
	if k == -1 {
		goto c3
	}
	az = base.F64_convert_i32_s(k)
c4:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto as
	}
	pN = base.I32_trunc_sat_f64_s(az)
c5:
	pO = b + 848
	Hb = 0
	Hc = *(*int32)(unsafe.Add(a, _consts[68]))
	pP = Hc + 2
	hG = *(*int32)(unsafe.Add(a, _consts[69]))
	if pP <= hG {
		goto c6
	}
	if hG != 0 {
		goto c7
	}
	dg = float64(4096)
c8:
	if base.F64_gt(dg, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(dg, float64(2.147483648e+09)) == 0 {
		goto at
	}
	pQ = base.I32_trunc_sat_f64_s(dg)
c9:
	ae = pQ
da:
	if ae < pP {
		ae = ae << 1
		goto da
	}
	if uint32(ae) < 8193 {
		goto db
	}
	He = Fn3718(m, ae, 0)
	a = m.M
	cn = He
m:
	pS = 2147483647
	if uint32(cn) < uint32(pS) {
		goto dc
	}
	hI = pS
dd:
	wt = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wt, float64(0)) != 0 {
		goto au
	}
	Hm = 0
	pT = *(*int32)(unsafe.Add(a, _consts[68]))
	if pT == Hm {
		goto au
	}
	pU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, pU+hI, pU+base.I32_trunc_sat_f64_u(wt), pT)
au:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Hn = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(hI)
	*(*int32)(unsafe.Add(a, _consts[69])) = ae
c6:
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(pO)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(pO))) = u4
	Ho = 0
	pV = *(*int32)(unsafe.Add(a, _consts[68]))
	hJ = pV + 2
	*(*int32)(unsafe.Add(a, _consts[68])) = hJ
	PP = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(pV+(c+base.I32_trunc_sat_f64_u(PP))))) = uint16(pN)
	if ew == Ho {
		goto de
	}
	pW = b + 848
	Hp = 0
	PQ = *(*float64)(unsafe.Add(a, _consts[65]))
	Hq = *(*int32)(unsafe.Add(a, uint32(hp+base.I32_trunc_sat_f64_u(PQ))+4))
	Hr = m.G0
	pX = 16
	hK = Hr - pX
	m.G0 = hK
	pY = 2
	Fn1609(m, hK, pY)
	a = m.M
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(pW))) = u5
	*(*int64)(unsafe.Add(a, uint32(pW)+8)) = u5
	pZ = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = pZ + pY
	Hs = *(*int32)(unsafe.Add(a, _consts[1]))
	PR = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(pZ+(Hs+base.I32_trunc_sat_f64_u(PR))))) = uint16(Hq)
	m.G0 = hK + pX
a:
	vM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vM
	*(*int64)(unsafe.Add(a, uint32(l0))) = vM
	m.G0 = b + 864
	return
av:
	vN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vN
	vO = 4676509925466177536
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vO
	*(*int64)(unsafe.Add(a, uint32(b))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vN
	Fn1729(m, b, b)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn1744(m, b+848, hn, j)
	a = m.M
	NH = m.ExcPending
	if NH != 0 {
		goto b
	}
	goto a
cG:
	if j != 0 {
		goto dg
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ox == -1 {
		goto a
	}
	hj = ox
dh:
	Fn1744(m, b+848, hj, 0)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto b
	}
	Pz = *(*float64)(unsafe.Add(a, _consts[65]))
	oy = *(*int32)(unsafe.Add(a, uint32(c+hj*24+base.I32_trunc_sat_f64_u(Pz))+16))
	if oy != -1 {
		hj = oy
		goto dh
	}
	goto a
cF:
	Em = 0
	Pl = *(*float64)(unsafe.Add(a, _consts[71]))
	uI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uI
	uJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uI
	nH = base.I32_trunc_sat_f64_u(Pl)
	Fn3801(m, b+848, nH, b+656)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(c+nH)))
	bE = base.F64_add(base.F64_convert_i32_u(En), float64(-1))
	if base.F64_gt(bE, float64(-2.147483649e+09)) == Em {
		goto aw
	}
	if base.F64_lt(bE, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	cd = base.I32_trunc_sat_f64_s(bE)
di:
	Pm = *(*float64)(unsafe.Add(a, _consts[65]))
	ed = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pm))+12))
	if ed != -1 {
		goto dj
	}
	fp = base.F64_convert_i32_s(cd)
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Py = *(*float64)(unsafe.Add(a, _consts[71]))
	ov = base.I32_trunc_sat_f64_u(Py)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ov)
	if -1 < cd {
		eo = cd
		goto dl
	}
	if base.F64_gt(fp, float64(0)) != 0 {
		goto dm
	}
	ow = 0
dn:
	eo = ow
dl:
	if 2147483646 < uint32(eo) {
		goto ax
	}
	if base.F64_ne(fp, base.F64_convert_i32_u(eo)) != 0 {
		goto ax
	}
	FK = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FK)
	uS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uS
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N7
	Fn3793(m, ov, eo, b+448)
	a = m.M
	goto a
cE:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C2 = 0
	Pc = *(*float64)(unsafe.Add(a, _consts[71]))
	uA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uA
	uB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uA
	mX = base.I32_trunc_sat_f64_u(Pc)
	Fn3801(m, b+848, mX, b+432)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, uint32(c+mX)))
	bD = base.F64_add(base.F64_convert_i32_u(C3), float64(-1))
	if base.F64_gt(bD, float64(-2.147483649e+09)) == C2 {
		goto ay
	}
	if base.F64_lt(bD, float64(2.147483648e+09)) == 0 {
		goto ay
	}
	d5 = base.I32_trunc_sat_f64_s(bD)
do:
	m0 = b + 848
	C4 = 0
	C5 = *(*int32)(unsafe.Add(a, _consts[68]))
	m1 = C5 + 1
	gL = *(*int32)(unsafe.Add(a, _consts[69]))
	if m1 <= gL {
		goto dp
	}
	if gL != 0 {
		goto dq
	}
	c4 = float64(4096)
dr:
	if base.F64_gt(c4, float64(-2.147483649e+09)) == 0 {
		goto az
	}
	if base.F64_lt(c4, float64(2.147483648e+09)) == 0 {
		goto az
	}
	m2 = base.I32_trunc_sat_f64_s(c4)
ds:
	R = m2
dt:
	if R < m1 {
		R = R << 1
		goto dt
	}
	if uint32(R) < 8193 {
		goto du
	}
	C7 = Fn3718(m, R, 0)
	a = m.M
	b8 = C7
n:
	m4 = 2147483647
	if uint32(b8) < uint32(m4) {
		goto dv
	}
	gN = m4
dw:
	wg = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wg, float64(0)) != 0 {
		goto aA
	}
	Df = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[68]))
	if m5 == Df {
		goto aA
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, m6+gN, m6+base.I32_trunc_sat_f64_u(wg), m5)
aA:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Dg = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gN)
	*(*int32)(unsafe.Add(a, _consts[69])) = R
dp:
	uC = 0
	*(*int64)(unsafe.Add(a, uint32(m0)+8)) = uC
	*(*int64)(unsafe.Add(a, uint32(m0))) = uC
	Dh = 0
	Pd = *(*float64)(unsafe.Add(a, _consts[67]))
	Di = *(*int32)(unsafe.Add(a, _consts[68]))
	Dj = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pd)+Di))) = uint8(Dj)
	m7 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = m7 + 1
	m8 = b + 848
	m9 = m7 + 2
	gO = *(*int32)(unsafe.Add(a, _consts[69]))
	if m9 <= gO {
		goto dx
	}
	if gO != 0 {
		goto dy
	}
	c5 = float64(4096)
dz:
	if base.F64_gt(c5, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(c5, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	na = base.I32_trunc_sat_f64_s(c5)
dA:
	S = na
dB:
	if S < m9 {
		S = S << 1
		goto dB
	}
	if uint32(S) < 8193 {
		goto dC
	}
	Dl = Fn3718(m, S, 0)
	a = m.M
	b9 = Dl
o:
	nc = 2147483647
	if uint32(b9) < uint32(nc) {
		goto dD
	}
	gQ = nc
dE:
	wh = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wh, float64(0)) != 0 {
		goto aC
	}
	Dt = 0
	nd = *(*int32)(unsafe.Add(a, _consts[68]))
	if nd == Dt {
		goto aC
	}
	ne = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ne+gQ, ne+base.I32_trunc_sat_f64_u(wh), nd)
aC:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Du = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gQ)
	*(*int32)(unsafe.Add(a, _consts[69])) = S
dx:
	uD = 0
	*(*int64)(unsafe.Add(a, uint32(m8)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(m8))) = uD
	Dv = 0
	Pe = *(*float64)(unsafe.Add(a, _consts[67]))
	Dw = *(*int32)(unsafe.Add(a, _consts[68]))
	nf = 1
	Dx = mW & nf
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pe)+Dw))) = uint8(Dx)
	ng = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ng + nf
	nh = b + 848
	ni = ng + 2
	gR = *(*int32)(unsafe.Add(a, _consts[69]))
	if ni <= gR {
		goto dF
	}
	if gR != 0 {
		goto dG
	}
	c6 = float64(4096)
dH:
	if base.F64_gt(c6, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(c6, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	nj = base.I32_trunc_sat_f64_s(c6)
dI:
	T = nj
dJ:
	if T < ni {
		T = T << 1
		goto dJ
	}
	if uint32(T) < 8193 {
		goto dK
	}
	Dz = Fn3718(m, T, 0)
	a = m.M
	ca = Dz
p:
	nl = 2147483647
	if uint32(ca) < uint32(nl) {
		goto dL
	}
	gT = nl
dM:
	wi = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wi, float64(0)) != 0 {
		goto aE
	}
	DH = 0
	nm = *(*int32)(unsafe.Add(a, _consts[68]))
	if nm == DH {
		goto aE
	}
	nn = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, nn+gT, nn+base.I32_trunc_sat_f64_u(wi), nm)
aE:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	DI = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gT)
	*(*int32)(unsafe.Add(a, _consts[69])) = T
dF:
	uE = 0
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = uE
	*(*int64)(unsafe.Add(a, uint32(nh))) = uE
	DJ = 0
	Pf = *(*float64)(unsafe.Add(a, _consts[67]))
	DK = *(*int32)(unsafe.Add(a, _consts[68]))
	gU = 1
	no = int32(uint32(mW)>>(uint(gU)%32)) & gU
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pf)+DK))) = uint8(no)
	DL = *(*int32)(unsafe.Add(a, _consts[68]))
	np = DL + gU
	*(*int32)(unsafe.Add(a, _consts[68])) = np
	Pg = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(np)
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	NR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = NR
	d9 = b + 848
	nq = base.I32_trunc_sat_f64_u(Pg)
	Fn3801(m, d9, nq, b+416)
	a = m.M
	fn = base.F64_convert_i32_s(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e6
	NS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = NS
	Fn3801(m, d9, nq, b+400)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[68]))
	nr = DM + 4
	gV = *(*int32)(unsafe.Add(a, _consts[69]))
	if nr <= gV {
		goto dN
	}
	if gV != 0 {
		goto dO
	}
	c7 = float64(4096)
dP:
	if base.F64_gt(c7, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(c7, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	ns = base.I32_trunc_sat_f64_s(c7)
dQ:
	U = ns
dR:
	if U < nr {
		U = U << 1
		goto dR
	}
	if uint32(U) < 8193 {
		goto dS
	}
	DO = Fn3718(m, U, 0)
	a = m.M
	cb = DO
q:
	nu = 2147483647
	if uint32(cb) < uint32(nu) {
		goto dT
	}
	gX = nu
dU:
	wj = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wj, float64(0)) != 0 {
		goto aG
	}
	DW = 0
	nv = *(*int32)(unsafe.Add(a, _consts[68]))
	if nv == DW {
		goto aG
	}
	nw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, nw+gX, nw+base.I32_trunc_sat_f64_u(wj), nv)
aG:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	DX = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gX)
	*(*int32)(unsafe.Add(a, _consts[69])) = U
dN:
	uF = 0
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = uF
	*(*int64)(unsafe.Add(a, uint32(d9))) = uF
	DY = 0
	Ph = *(*float64)(unsafe.Add(a, _consts[67]))
	DZ = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ph)+DZ))) = DY
	D0 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = D0 + 4
	Pi = *(*float64)(unsafe.Add(a, _consts[65]))
	nx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pi))+12))
	if nx == -1 {
		goto dV
	}
	Fn1744(m, b+848, nx, no)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto b
	}
dV:
	ny = b + 848
	D2 = 0
	D3 = *(*int32)(unsafe.Add(a, _consts[68]))
	nz = D3 + 1
	gY = *(*int32)(unsafe.Add(a, _consts[69]))
	if nz <= gY {
		goto dW
	}
	if gY != 0 {
		goto dX
	}
	c8 = float64(4096)
dY:
	if base.F64_gt(c8, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(c8, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	nA = base.I32_trunc_sat_f64_s(c8)
dZ:
	V = nA
d0:
	if V < nz {
		V = V << 1
		goto d0
	}
	if uint32(V) < 8193 {
		goto d1
	}
	D5 = Fn3718(m, V, 0)
	a = m.M
	cc = D5
r:
	nC = 2147483647
	if uint32(cc) < uint32(nC) {
		goto d2
	}
	g0 = nC
d3:
	wk = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wk, float64(0)) != 0 {
		goto aI
	}
	Ed = 0
	nD = *(*int32)(unsafe.Add(a, _consts[68]))
	if nD == Ed {
		goto aI
	}
	nE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, nE+g0, nE+base.I32_trunc_sat_f64_u(wk), nD)
aI:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Ee = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(g0)
	*(*int32)(unsafe.Add(a, _consts[69])) = V
dW:
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(ny))) = uG
	Ef = 0
	Pj = *(*float64)(unsafe.Add(a, _consts[67]))
	Eg = *(*int32)(unsafe.Add(a, _consts[68]))
	Eh = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pj)+Eg))) = uint8(Eh)
	Ei = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Ei + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pk = *(*float64)(unsafe.Add(a, _consts[71]))
	nF = base.I32_trunc_sat_f64_u(Pk)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(nF)
	if -1 < d5 {
		ec = d5
		goto d4
	}
	if base.F64_gt(fn, float64(0)) != 0 {
		goto d5
	}
	nG = 0
d6:
	ec = nG
d4:
	if 2147483646 < uint32(ec) {
		goto aJ
	}
	if base.F64_ne(fn, base.F64_convert_i32_u(ec)) != 0 {
		goto aJ
	}
	Ej = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Ej)
	uH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uH
	NT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NT
	Fn3793(m, nF, ec, b+336)
	a = m.M
	goto a
cD:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ma = b + 848
	BC = 0
	BD = *(*int32)(unsafe.Add(a, _consts[68]))
	mb = BD + 1
	gt = *(*int32)(unsafe.Add(a, _consts[69]))
	if mb <= gt {
		goto d7
	}
	if gt != 0 {
		goto d8
	}
	cY = float64(4096)
d9:
	if base.F64_gt(cY, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(cY, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	mc = base.I32_trunc_sat_f64_s(cY)
ea:
	K = mc
eb:
	if K < mb {
		K = K << 1
		goto eb
	}
	if uint32(K) < 8193 {
		goto ec
	}
	BF = Fn3718(m, K, 0)
	a = m.M
	b2 = BF
s:
	me = 2147483647
	if uint32(b2) < uint32(me) {
		goto ed
	}
	gv = me
ee:
	wa = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wa, float64(0)) != 0 {
		goto aL
	}
	BN = 0
	mf = *(*int32)(unsafe.Add(a, _consts[68]))
	if mf == BN {
		goto aL
	}
	mg = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, mg+gv, mg+base.I32_trunc_sat_f64_u(wa), mf)
aL:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	BO = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gv)
	*(*int32)(unsafe.Add(a, _consts[69])) = K
d7:
	uu = 0
	*(*int64)(unsafe.Add(a, uint32(ma)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(ma))) = uu
	BP = 0
	O5 = *(*float64)(unsafe.Add(a, _consts[67]))
	BQ = *(*int32)(unsafe.Add(a, _consts[68]))
	BR = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O5)+BQ))) = uint8(BR)
	mh = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = mh + 1
	mi = b + 848
	mj = mh + 3
	gw = *(*int32)(unsafe.Add(a, _consts[69]))
	if mj <= gw {
		goto ef
	}
	if gw != 0 {
		goto eg
	}
	cZ = float64(4096)
eh:
	if base.F64_gt(cZ, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(cZ, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	mk = base.I32_trunc_sat_f64_s(cZ)
ei:
	L = mk
ej:
	if L < mj {
		L = L << 1
		goto ej
	}
	if uint32(L) < 8193 {
		goto ek
	}
	BT = Fn3718(m, L, 0)
	a = m.M
	b3 = BT
t:
	mm = 2147483647
	if uint32(b3) < uint32(mm) {
		goto el
	}
	gy = mm
em:
	wb = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wb, float64(0)) != 0 {
		goto aN
	}
	B1 = 0
	mn = *(*int32)(unsafe.Add(a, _consts[68]))
	if mn == B1 {
		goto aN
	}
	mo = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, mo+gy, mo+base.I32_trunc_sat_f64_u(wb), mn)
aN:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	B2 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gy)
	*(*int32)(unsafe.Add(a, _consts[69])) = L
ef:
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(mi)+8)) = uv
	*(*int64)(unsafe.Add(a, uint32(mi))) = uv
	B3 = 0
	mp = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = mp + 2
	O6 = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(mp+(c+base.I32_trunc_sat_f64_u(O6))))) = uint16(l9)
	mq = b + 848
	B4 = *(*int32)(unsafe.Add(a, _consts[68]))
	mr = B4 + 1
	gz = *(*int32)(unsafe.Add(a, _consts[69]))
	if mr <= gz {
		goto en
	}
	if gz != 0 {
		goto eo
	}
	c0 = float64(4096)
ep:
	if base.F64_gt(c0, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(c0, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	ms = base.I32_trunc_sat_f64_s(c0)
eq:
	N = ms
er:
	if N < mr {
		N = N << 1
		goto er
	}
	if uint32(N) < 8193 {
		goto es
	}
	B6 = Fn3718(m, N, 0)
	a = m.M
	b4 = B6
u:
	mu = 2147483647
	if uint32(b4) < uint32(mu) {
		goto et
	}
	gB = mu
eu:
	wc = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto aP
	}
	Ce = 0
	mv = *(*int32)(unsafe.Add(a, _consts[68]))
	if mv == Ce {
		goto aP
	}
	mw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, mw+gB, mw+base.I32_trunc_sat_f64_u(wc), mv)
aP:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Cf = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gB)
	*(*int32)(unsafe.Add(a, _consts[69])) = N
en:
	uw = 0
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = uw
	*(*int64)(unsafe.Add(a, uint32(mq))) = uw
	Cg = 0
	O7 = *(*float64)(unsafe.Add(a, _consts[67]))
	Ch = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O7)+Ch))) = uint8(j)
	Ci = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Ci + 1
	O8 = *(*float64)(unsafe.Add(a, _consts[65]))
	mx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(O8))+12))
	if mx == -1 {
		goto ev
	}
	Fn1744(m, b+848, mx, j)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto b
	}
ev:
	my = b + 848
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[68]))
	mz = Cl + 1
	gC = *(*int32)(unsafe.Add(a, _consts[69]))
	if mz <= gC {
		goto ew
	}
	if gC != 0 {
		goto ex
	}
	c1 = float64(4096)
ey:
	if base.F64_gt(c1, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(c1, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	mA = base.I32_trunc_sat_f64_s(c1)
ez:
	O = mA
eA:
	if O < mz {
		O = O << 1
		goto eA
	}
	if uint32(O) < 8193 {
		goto eB
	}
	Cn = Fn3718(m, O, 0)
	a = m.M
	b5 = Cn
v:
	mC = 2147483647
	if uint32(b5) < uint32(mC) {
		goto eC
	}
	gE = mC
eD:
	wd = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wd, float64(0)) != 0 {
		goto aR
	}
	Cv = 0
	mD = *(*int32)(unsafe.Add(a, _consts[68]))
	if mD == Cv {
		goto aR
	}
	mE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, mE+gE, mE+base.I32_trunc_sat_f64_u(wd), mD)
aR:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Cw = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gE)
	*(*int32)(unsafe.Add(a, _consts[69])) = O
ew:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(my)+8)) = ux
	*(*int64)(unsafe.Add(a, uint32(my))) = ux
	Cx = 0
	O9 = *(*float64)(unsafe.Add(a, _consts[67]))
	Cy = *(*int32)(unsafe.Add(a, _consts[68]))
	Cz = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O9)+Cy))) = uint8(Cz)
	mF = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = mF + 1
	mG = b + 848
	mH = mF + 3
	gF = *(*int32)(unsafe.Add(a, _consts[69]))
	if mH <= gF {
		goto eE
	}
	if gF != 0 {
		goto eF
	}
	c2 = float64(4096)
eG:
	if base.F64_gt(c2, float64(-2.147483649e+09)) == 0 {
		goto aS
	}
	if base.F64_lt(c2, float64(2.147483648e+09)) == 0 {
		goto aS
	}
	mI = base.I32_trunc_sat_f64_s(c2)
eH:
	P = mI
eI:
	if P < mH {
		P = P << 1
		goto eI
	}
	if uint32(P) < 8193 {
		goto eJ
	}
	CB = Fn3718(m, P, 0)
	a = m.M
	b6 = CB
w:
	mK = 2147483647
	if uint32(b6) < uint32(mK) {
		goto eK
	}
	gH = mK
eL:
	we = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(we, float64(0)) != 0 {
		goto aT
	}
	CJ = 0
	mL = *(*int32)(unsafe.Add(a, _consts[68]))
	if mL == CJ {
		goto aT
	}
	mM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, mM+gH, mM+base.I32_trunc_sat_f64_u(we), mL)
aT:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	CK = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gH)
	*(*int32)(unsafe.Add(a, _consts[69])) = P
eE:
	uy = 0
	*(*int64)(unsafe.Add(a, uint32(mG)+8)) = uy
	*(*int64)(unsafe.Add(a, uint32(mG))) = uy
	CL = 0
	mN = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = mN + 2
	Pa = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(mN+(c+base.I32_trunc_sat_f64_u(Pa))))) = uint16(l9)
	mO = b + 848
	CM = *(*int32)(unsafe.Add(a, _consts[68]))
	mP = CM + 1
	gI = *(*int32)(unsafe.Add(a, _consts[69]))
	if mP <= gI {
		goto eM
	}
	if gI != 0 {
		goto eN
	}
	c3 = float64(4096)
eO:
	if base.F64_gt(c3, float64(-2.147483649e+09)) == 0 {
		goto aU
	}
	if base.F64_lt(c3, float64(2.147483648e+09)) == 0 {
		goto aU
	}
	mQ = base.I32_trunc_sat_f64_s(c3)
eP:
	Q = mQ
eQ:
	if Q < mP {
		Q = Q << 1
		goto eQ
	}
	if uint32(Q) < 8193 {
		goto eR
	}
	CO = Fn3718(m, Q, 0)
	a = m.M
	b7 = CO
x:
	mS = 2147483647
	if uint32(b7) < uint32(mS) {
		goto eS
	}
	gK = mS
eT:
	wf = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wf, float64(0)) != 0 {
		goto aV
	}
	CW = 0
	mT = *(*int32)(unsafe.Add(a, _consts[68]))
	if mT == CW {
		goto aV
	}
	mU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, mU+gK, mU+base.I32_trunc_sat_f64_u(wf), mT)
aV:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	CX = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gK)
	*(*int32)(unsafe.Add(a, _consts[69])) = Q
eM:
	uz = 0
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = uz
	*(*int64)(unsafe.Add(a, uint32(mO))) = uz
	CY = 0
	Pb = *(*float64)(unsafe.Add(a, _consts[67]))
	CZ = *(*int32)(unsafe.Add(a, _consts[68]))
	mV = 1
	C0 = mV - j
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pb)+CZ))) = uint8(C0)
	C1 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = C1 + mV
	goto a
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Ad != 1 {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	OW = *(*float64)(unsafe.Add(a, _consts[73]))
	ld = base.I32_trunc_sat_f64_u(OW)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ld)
	i7 = base.F64_convert_i32_s(dT)
	if -1 < dT {
		aO = dT
		goto eV
	}
	if base.F64_gt(i7, float64(0)) != 0 {
		goto eW
	}
	le = 0
eX:
	aO = le
eV:
	if 2147483646 < uint32(aO) {
		goto aW
	}
	if base.F64_ne(i7, base.F64_convert_i32_u(aO)) != 0 {
		goto aW
	}
	i8 = float64(0)
	ga = c + ld
	Ae = *(*int32)(unsafe.Add(a, uint32(ga)))
	if uint32(Ae) <= uint32(aO) {
		bC = i8
		goto f
	}
	Af = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if uint32(Af) <= uint32(aO) {
		bC = i8
		goto f
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(c+Ag+aO<<3)))
	if bz == 0 {
		bC = i8
		goto f
	}
	if 18444492273895866367 < uint64(bz) {
		goto eY
	}
	bC = base.F64_reinterpret_i64(bz)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	lg = base.I32_trunc_sat_f64_u(bC)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(lg)
	Ai = 0
	OY = *(*float64)(unsafe.Add(a, _consts[65]))
	Aj = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(OY))+8))
	lh = b + 848
	Ak = *(*int32)(unsafe.Add(a, _consts[68]))
	li = Ak + 1
	gb = *(*int32)(unsafe.Add(a, _consts[69]))
	if li <= gb {
		goto eZ
	}
	if gb != 0 {
		goto e0
	}
	cT = float64(4096)
e1:
	if base.F64_gt(cT, float64(-2.147483649e+09)) == 0 {
		goto aX
	}
	if base.F64_lt(cT, float64(2.147483648e+09)) == 0 {
		goto aX
	}
	lj = base.I32_trunc_sat_f64_s(cT)
e2:
	F = lj
e3:
	if F < li {
		F = F << 1
		goto e3
	}
	if uint32(F) < 8193 {
		goto e4
	}
	Am = Fn3718(m, F, 0)
	a = m.M
	bW = Am
y:
	ll = 2147483647
	if uint32(bW) < uint32(ll) {
		goto e5
	}
	gd = ll
e6:
	v4 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v4, float64(0)) != 0 {
		goto aY
	}
	Au = 0
	lm = *(*int32)(unsafe.Add(a, _consts[68]))
	if lm == Au {
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ln+gd, ln+base.I32_trunc_sat_f64_u(v4), lm)
aY:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Av = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gd)
	*(*int32)(unsafe.Add(a, _consts[69])) = F
eZ:
	uo = 0
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(lh))) = uo
	Aw = 0
	OZ = *(*float64)(unsafe.Add(a, _consts[67]))
	Ax = *(*int32)(unsafe.Add(a, _consts[68]))
	if Aj != 0 {
		goto e7
	}
	lo = 21
e8:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OZ)+Ax))) = uint8(lo)
	Ay = 0
	Az = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Az + 1
	aQ = c + lg
	ge = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if -1 < ge {
		lr = ge
		goto e9
	}
	i9 = base.F64_convert_i32_u(ge)
	if base.F64_lt(i9, float64(0)) != 0 {
		goto fa
	}
	lp = 2147483647
fb:
	if base.F64_ne(i9, i9) != 0 {
		goto fc
	}
	lq = lp
fd:
	lr = lq
e9:
	ls = b + 848
	AA = 0
	AB = *(*int32)(unsafe.Add(a, _consts[68]))
	lt = AB + 2
	gf = *(*int32)(unsafe.Add(a, _consts[69]))
	if lt <= gf {
		goto fe
	}
	if gf != 0 {
		goto ff
	}
	cU = float64(4096)
fg:
	if base.F64_gt(cU, float64(-2.147483649e+09)) == 0 {
		goto aZ
	}
	if base.F64_lt(cU, float64(2.147483648e+09)) == 0 {
		goto aZ
	}
	lu = base.I32_trunc_sat_f64_s(cU)
fh:
	G = lu
fi:
	if G < lt {
		G = G << 1
		goto fi
	}
	if uint32(G) < 8193 {
		goto fj
	}
	AD = Fn3718(m, G, 0)
	a = m.M
	bX = AD
z:
	lw = 2147483647
	if uint32(bX) < uint32(lw) {
		goto fk
	}
	gh = lw
fl:
	v5 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v5, float64(0)) != 0 {
		goto a0
	}
	AL = 0
	lx = *(*int32)(unsafe.Add(a, _consts[68]))
	if lx == AL {
		goto a0
	}
	ly = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ly+gh, ly+base.I32_trunc_sat_f64_u(v5), lx)
a0:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	AM = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gh)
	*(*int32)(unsafe.Add(a, _consts[69])) = G
fe:
	up = 0
	*(*int64)(unsafe.Add(a, uint32(ls)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(ls))) = up
	AN = 0
	lz = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = lz + 2
	O0 = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(lz+(c+base.I32_trunc_sat_f64_u(O0))))) = uint16(lr)
	AO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if AO == AN {
		goto a
	}
	bY = 0
	fm = float64(0)
fm:
	if -1 < bY {
		aS = bY
		goto fn
	}
	if base.F64_gt(fm, float64(0)) != 0 {
		goto fo
	}
	lA = 0
fp:
	aS = lA
fn:
	if 2147483646 < uint32(aS) {
		goto a1
	}
	if base.F64_ne(fm, base.F64_convert_i32_u(aS)) != 0 {
		goto a1
	}
	ja = float64(0)
	AP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(AP) <= uint32(aS) {
		n = ja
		goto g
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(AQ) <= uint32(aS) {
		n = ja
		goto g
	}
	AR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bA = *(*int64)(unsafe.Add(a, uint32(c+AR+aS<<3)))
	if bA == 0 {
		n = ja
		goto g
	}
	if 18444492273895866367 < uint64(bA) {
		goto fq
	}
	n = base.F64_reinterpret_i64(bA)
g:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto a2
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto a2
	}
	lE = base.I32_trunc_sat_f64_s(n)
fr:
	lF = b + 848
	AT = 0
	AU = *(*int32)(unsafe.Add(a, _consts[68]))
	lG = AU + 2
	gi = *(*int32)(unsafe.Add(a, _consts[69]))
	if lG <= gi {
		goto fs
	}
	if gi != 0 {
		goto ft
	}
	cV = float64(4096)
fu:
	if base.F64_gt(cV, float64(-2.147483649e+09)) == 0 {
		goto a3
	}
	if base.F64_lt(cV, float64(2.147483648e+09)) == 0 {
		goto a3
	}
	lH = base.I32_trunc_sat_f64_s(cV)
fv:
	H = lH
fw:
	if H < lG {
		H = H << 1
		goto fw
	}
	if uint32(H) < 8193 {
		goto fx
	}
	AW = Fn3718(m, H, 0)
	a = m.M
	bZ = AW
A:
	lJ = 2147483647
	if uint32(bZ) < uint32(lJ) {
		goto fy
	}
	gk = lJ
fz:
	v6 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v6, float64(0)) != 0 {
		goto a4
	}
	A4 = 0
	lK = *(*int32)(unsafe.Add(a, _consts[68]))
	if lK == A4 {
		goto a4
	}
	lL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, lL+gk, lL+base.I32_trunc_sat_f64_u(v6), lK)
a4:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	A5 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gk)
	*(*int32)(unsafe.Add(a, _consts[69])) = H
fs:
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(lF)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(lF))) = ur
	A6 = 0
	lM = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = lM + 2
	O2 = *(*float64)(unsafe.Add(a, _consts[67]))
	lN = 1
	A7 = lE + lN
	*(*uint16)(unsafe.Add(a, uint32(lM+(c+base.I32_trunc_sat_f64_u(O2))))) = uint16(A7)
	lO = bY + lN
	if lO < bY {
		goto fA
	}
	gl = lO
fB:
	v7 = base.F64_convert_i32_s(gl)
	A8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(v7, base.F64_convert_i32_u(A8)) != 0 {
		bY = gl
		fm = v7
		goto fm
	}
	goto a
cB:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if k2&16 != 0 {
		goto fC
	}
	v2 = float64(22)
fD:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = v2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(k2 & 3)
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = NK
	Fn3820(m, b+848, b+256, b+240)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_gt(bB, float64(-2.147483649e+09)) == 0 {
		goto a5
	}
	if base.F64_lt(bB, float64(2.147483648e+09)) == 0 {
		goto a5
	}
	k5 = base.I32_trunc_sat_f64_s(bB)
fE:
	k6 = b + 848
	zX = 0
	zY = *(*int32)(unsafe.Add(a, _consts[68]))
	k7 = zY + 1
	f7 = *(*int32)(unsafe.Add(a, _consts[69]))
	if k7 <= f7 {
		goto fF
	}
	if f7 != 0 {
		goto fG
	}
	cS = float64(4096)
fH:
	if base.F64_gt(cS, float64(-2.147483649e+09)) == 0 {
		goto a6
	}
	if base.F64_lt(cS, float64(2.147483648e+09)) == 0 {
		goto a6
	}
	k8 = base.I32_trunc_sat_f64_s(cS)
fI:
	E = k8
fJ:
	if E < k7 {
		E = E << 1
		goto fJ
	}
	if uint32(E) < 8193 {
		goto fK
	}
	z0 = Fn3718(m, E, 0)
	a = m.M
	bV = z0
B:
	la = 2147483647
	if uint32(bV) < uint32(la) {
		goto fL
	}
	f9 = la
fM:
	v3 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v3, float64(0)) != 0 {
		goto a7
	}
	z8 = 0
	lb = *(*int32)(unsafe.Add(a, _consts[68]))
	if lb == z8 {
		goto a7
	}
	lc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, lc+f9, lc+base.I32_trunc_sat_f64_u(v3), lb)
a7:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	z9 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(f9)
	*(*int32)(unsafe.Add(a, _consts[69])) = E
fF:
	um = 0
	*(*int64)(unsafe.Add(a, uint32(k6)+8)) = um
	*(*int64)(unsafe.Add(a, uint32(k6))) = um
	Aa = 0
	OV = *(*float64)(unsafe.Add(a, _consts[67]))
	Ab = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OV)+Ab))) = uint8(k5)
	Ac = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Ac + 1
	goto a
cA:
	kV = b + 848
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[68]))
	kW = zH + 1
	f4 = *(*int32)(unsafe.Add(a, _consts[69]))
	if kW <= f4 {
		goto fN
	}
	if f4 != 0 {
		goto fO
	}
	cR = float64(4096)
fP:
	if base.F64_gt(cR, float64(-2.147483649e+09)) == 0 {
		goto a8
	}
	if base.F64_lt(cR, float64(2.147483648e+09)) == 0 {
		goto a8
	}
	kX = base.I32_trunc_sat_f64_s(cR)
fQ:
	D = kX
fR:
	if D < kW {
		D = D << 1
		goto fR
	}
	if uint32(D) < 8193 {
		goto fS
	}
	zJ = Fn3718(m, D, 0)
	a = m.M
	bU = zJ
C:
	kZ = 2147483647
	if uint32(bU) < uint32(kZ) {
		goto fT
	}
	f6 = kZ
fU:
	v1 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v1, float64(0)) != 0 {
		goto a9
	}
	zR = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[68]))
	if k0 == zR {
		goto a9
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, k1+f6, k1+base.I32_trunc_sat_f64_u(v1), k0)
a9:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	zS = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(f6)
	*(*int32)(unsafe.Add(a, _consts[69])) = D
fN:
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(kV)+8)) = ul
	*(*int64)(unsafe.Add(a, uint32(kV))) = ul
	zT = 0
	OU = *(*float64)(unsafe.Add(a, _consts[67]))
	zU = *(*int32)(unsafe.Add(a, _consts[68]))
	zV = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OU)+zU))) = uint8(zV)
	zW = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = zW + 1
	goto a
cz:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch dI {
	case 0:
		goto fV
	default:
	case 2:
		goto fW
	}
	OO = *(*float64)(unsafe.Add(a, _consts[66]))
	dL = base.I32_trunc_sat_f64_u(OO)
D:
	kn = dI + dH
	yR = *(*int32)(unsafe.Add(a, uint32(c+dL+kn<<3+-4)))
	if 255 < yR {
		goto fX
	}
	ko = b + 848
	yS = 0
	yT = *(*int32)(unsafe.Add(a, _consts[68]))
	kp = yT + 1
	fS = *(*int32)(unsafe.Add(a, _consts[69]))
	if kp <= fS {
		goto fY
	}
	if fS != 0 {
		goto fZ
	}
	cO = float64(4096)
f0:
	if base.F64_gt(cO, float64(-2.147483649e+09)) == 0 {
		goto ba
	}
	if base.F64_lt(cO, float64(2.147483648e+09)) == 0 {
		goto ba
	}
	kq = base.I32_trunc_sat_f64_s(cO)
f1:
	A = kq
f2:
	if A < kp {
		A = A << 1
		goto f2
	}
	if uint32(A) < 8193 {
		goto f3
	}
	yV = Fn3718(m, A, 0)
	a = m.M
	bQ = yV
E:
	ks = 2147483647
	if uint32(bQ) < uint32(ks) {
		goto f4
	}
	fU = ks
f5:
	vW = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vW, float64(0)) != 0 {
		goto bb
	}
	y3 = 0
	kt = *(*int32)(unsafe.Add(a, _consts[68]))
	if kt == y3 {
		goto bb
	}
	ku = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ku+fU, ku+base.I32_trunc_sat_f64_u(vW), kt)
bb:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	y4 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fU)
	*(*int32)(unsafe.Add(a, _consts[69])) = A
fY:
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = ui
	*(*int64)(unsafe.Add(a, uint32(ko))) = ui
	y5 = 0
	OP = *(*float64)(unsafe.Add(a, _consts[67]))
	y6 = *(*int32)(unsafe.Add(a, _consts[68]))
	y7 = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OP)+y6))) = uint8(y7)
	kv = *(*int32)(unsafe.Add(a, _consts[68]))
	fV = kv + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = fV
	kw = b + 848
	kx = kv + 33
	fW = *(*int32)(unsafe.Add(a, _consts[69]))
	if kx <= fW {
		goto f6
	}
	if fW != 0 {
		goto f7
	}
	cP = float64(4096)
f8:
	if base.F64_gt(cP, float64(-2.147483649e+09)) == 0 {
		goto bc
	}
	if base.F64_lt(cP, float64(2.147483648e+09)) == 0 {
		goto bc
	}
	ky = base.I32_trunc_sat_f64_s(cP)
f9:
	B = ky
ga:
	if B < kx {
		B = B << 1
		goto ga
	}
	if uint32(B) < 8193 {
		goto gb
	}
	y9 = Fn3718(m, B, 0)
	a = m.M
	bR = y9
F:
	kA = 2147483647
	if uint32(bR) < uint32(kA) {
		goto gc
	}
	fY = kA
gd:
	vX = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vX, float64(0)) != 0 {
		goto bd
	}
	zh = 0
	kB = *(*int32)(unsafe.Add(a, _consts[68]))
	if kB == zh {
		goto bd
	}
	kC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, kC+fY, kC+base.I32_trunc_sat_f64_u(vX), kB)
bd:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	zi = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fY)
	*(*int32)(unsafe.Add(a, _consts[69])) = B
f6:
	uj = 0
	*(*int64)(unsafe.Add(a, uint32(kw)+8)) = uj
	*(*int64)(unsafe.Add(a, uint32(kw))) = uj
	zj = 0
	OQ = *(*float64)(unsafe.Add(a, _consts[67]))
	dO = c + base.I32_trunc_sat_f64_u(OQ) + fV
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(dO)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO))) = e4
	zk = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = zk + 32
	if dI < 1 {
		goto a
	}
	OR = *(*float64)(unsafe.Add(a, _consts[66]))
	dP = dH
	i6 = OR
ge:
	kD = base.I32_trunc_sat_f64_u(i6)
	kE = dP << 3
	kF = *(*int32)(unsafe.Add(a, uint32(c+kD+kE)))
	kG = c + kE
	zl = *(*int32)(unsafe.Add(a, uint32(kG+kD)+4))
	if zl < kF {
		vZ = i6
		goto gf
	}
	bS = kF
gg:
	OS = *(*float64)(unsafe.Add(a, _consts[67]))
	kH = bS>>3 + fV + base.I32_trunc_sat_f64_u(OS)
	kI = 2147483647
	if uint32(kH) < uint32(kI) {
		goto gh
	}
	kJ = kI
gi:
	kK = c + kJ
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = 1
	zn = int32(int64(zm) | int64(kL<<(uint(bS&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(zn)
	kM = bS + kL
	if kM < bS {
		goto gj
	}
	fZ = kM
gk:
	vY = *(*float64)(unsafe.Add(a, _consts[66]))
	zo = *(*int32)(unsafe.Add(a, uint32(kG+base.I32_trunc_sat_f64_u(vY))+4))
	if fZ <= zo {
		bS = fZ
		goto gg
	}
	vZ = vY
gf:
	kN = dP + 1
	if kN < dP {
		goto gl
	}
	f0 = kN
gm:
	if f0 < kn {
		dP = f0
		i6 = vZ
		goto ge
	}
	goto a
cy:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 255 < bI {
		goto gn
	}
	jf = b + 848
	wU = 0
	wV = *(*int32)(unsafe.Add(a, _consts[68]))
	jg = wV + 1
	fs = *(*int32)(unsafe.Add(a, _consts[69]))
	if jg <= fs {
		goto gp
	}
	if fs != 0 {
		goto gq
	}
	cH = float64(4096)
gr:
	if base.F64_gt(cH, float64(-2.147483649e+09)) == 0 {
		goto be
	}
	if base.F64_lt(cH, float64(2.147483648e+09)) == 0 {
		goto be
	}
	jh = base.I32_trunc_sat_f64_s(cH)
gs:
	t = jh
gt:
	if t < jg {
		t = t << 1
		goto gt
	}
	if uint32(t) < 8193 {
		goto gu
	}
	wX = Fn3718(m, t, 0)
	a = m.M
	bJ = wX
G:
	jj = 2147483647
	if uint32(bJ) < uint32(jj) {
		goto gv
	}
	fu = jj
gw:
	vP = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vP, float64(0)) != 0 {
		goto bf
	}
	w5 = 0
	jk = *(*int32)(unsafe.Add(a, _consts[68]))
	if jk == w5 {
		goto bf
	}
	jl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, jl+fu, jl+base.I32_trunc_sat_f64_u(vP), jk)
bf:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	w6 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fu)
	*(*int32)(unsafe.Add(a, _consts[69])) = t
gp:
	t8 = 0
	*(*int64)(unsafe.Add(a, uint32(jf)+8)) = t8
	*(*int64)(unsafe.Add(a, uint32(jf))) = t8
	w7 = 0
	OB = *(*float64)(unsafe.Add(a, _consts[67]))
	w8 = *(*int32)(unsafe.Add(a, _consts[68]))
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OB)+w8))) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = jn + jm
	jo = b + 848
	jp = jn + 2
	fv = *(*int32)(unsafe.Add(a, _consts[69]))
	if jp <= fv {
		goto gx
	}
	if fv != 0 {
		goto gy
	}
	cI = float64(4096)
gz:
	if base.F64_gt(cI, float64(-2.147483649e+09)) == 0 {
		goto bg
	}
	if base.F64_lt(cI, float64(2.147483648e+09)) == 0 {
		goto bg
	}
	jq = base.I32_trunc_sat_f64_s(cI)
gA:
	u = jq
gB:
	if u < jp {
		u = u << 1
		goto gB
	}
	if uint32(u) < 8193 {
		goto gC
	}
	xa = Fn3718(m, u, 0)
	a = m.M
	bK = xa
H:
	js = 2147483647
	if uint32(bK) < uint32(js) {
		goto gD
	}
	fx = js
gE:
	vQ = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vQ, float64(0)) != 0 {
		goto bh
	}
	xi = 0
	jt = *(*int32)(unsafe.Add(a, _consts[68]))
	if jt == xi {
		goto bh
	}
	ju = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ju+fx, ju+base.I32_trunc_sat_f64_u(vQ), jt)
bh:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	xj = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fx)
	*(*int32)(unsafe.Add(a, _consts[69])) = u
gx:
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(jo)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(jo))) = t9
	xk = 0
	OC = *(*float64)(unsafe.Add(a, _consts[67]))
	xl = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OC)+xl))) = uint8(bI)
	xm = *(*int32)(unsafe.Add(a, _consts[68]))
	fK = xm + 1
bi:
	*(*int32)(unsafe.Add(a, _consts[68])) = fK
	goto a
gn:
	if 65535 < uint32(bI) {
		goto gF
	}
	jv = b + 848
	xn = 0
	xo = *(*int32)(unsafe.Add(a, _consts[68]))
	jw = xo + 1
	fy = *(*int32)(unsafe.Add(a, _consts[69]))
	if jw <= fy {
		goto gG
	}
	if fy != 0 {
		goto gH
	}
	cJ = float64(4096)
gI:
	if base.F64_gt(cJ, float64(-2.147483649e+09)) == 0 {
		goto bj
	}
	if base.F64_lt(cJ, float64(2.147483648e+09)) == 0 {
		goto bj
	}
	jx = base.I32_trunc_sat_f64_s(cJ)
gJ:
	v = jx
gK:
	if v < jw {
		v = v << 1
		goto gK
	}
	if uint32(v) < 8193 {
		goto gL
	}
	xq = Fn3718(m, v, 0)
	a = m.M
	bL = xq
I:
	jz = 2147483647
	if uint32(bL) < uint32(jz) {
		goto gM
	}
	fA = jz
gN:
	vR = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vR, float64(0)) != 0 {
		goto bk
	}
	xy = 0
	jA = *(*int32)(unsafe.Add(a, _consts[68]))
	if jA == xy {
		goto bk
	}
	jB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, jB+fA, jB+base.I32_trunc_sat_f64_u(vR), jA)
bk:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	xz = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, _consts[69])) = v
gG:
	ua = 0
	*(*int64)(unsafe.Add(a, uint32(jv)+8)) = ua
	*(*int64)(unsafe.Add(a, uint32(jv))) = ua
	xA = 0
	OD = *(*float64)(unsafe.Add(a, _consts[67]))
	xB = *(*int32)(unsafe.Add(a, _consts[68]))
	xC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OD)+xB))) = uint8(xC)
	jC = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = jC + 1
	jD = b + 848
	jE = jC + 3
	fB = *(*int32)(unsafe.Add(a, _consts[69]))
	if jE <= fB {
		goto gO
	}
	if fB != 0 {
		goto gP
	}
	cK = float64(4096)
gQ:
	if base.F64_gt(cK, float64(-2.147483649e+09)) == 0 {
		goto bl
	}
	if base.F64_lt(cK, float64(2.147483648e+09)) == 0 {
		goto bl
	}
	jF = base.I32_trunc_sat_f64_s(cK)
gR:
	w = jF
gS:
	if w < jE {
		w = w << 1
		goto gS
	}
	if uint32(w) < 8193 {
		goto gT
	}
	xE = Fn3718(m, w, 0)
	a = m.M
	bM = xE
J:
	jH = 2147483647
	if uint32(bM) < uint32(jH) {
		goto gU
	}
	fD = jH
gV:
	vS = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vS, float64(0)) != 0 {
		goto bm
	}
	xM = 0
	jI = *(*int32)(unsafe.Add(a, _consts[68]))
	if jI == xM {
		goto bm
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, jJ+fD, jJ+base.I32_trunc_sat_f64_u(vS), jI)
bm:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	xN = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fD)
	*(*int32)(unsafe.Add(a, _consts[69])) = w
gO:
	ub = 0
	*(*int64)(unsafe.Add(a, uint32(jD)+8)) = ub
	*(*int64)(unsafe.Add(a, uint32(jD))) = ub
	xO = 0
	OE = *(*float64)(unsafe.Add(a, _consts[67]))
	jK = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OE)+jK))) = uint16(bI)
	fK = jK + 2
	goto bi
be:
	wW = Fn3705(m, cH)
	a = m.M
	jh = wW
	goto gs
gq:
	cH = base.F64_convert_i32_s(fs)
	goto gr
gu:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[74]))))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1)+uint32(_consts[5]))))
	ft = ji * 12
	aC = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[6])))
	wY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[7])))
	if uint32(wY) <= uint32(aC) {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[6]))) = aC + dB
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[8]))
	w1 = 254
	*(*uint8)(unsafe.Add(a, uint32(w0+int32(uint32(aC)>>4)))) = uint8(w1)
	if dB == wZ {
		bJ = aC
		goto G
	}
	w2 = 0
	w3 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, w3+aC, w2, dB)
	bJ = aC
	goto G
gW:
	w4 = Fn3718(m, dB, 0)
	a = m.M
	bJ = w4
	goto G
gv:
	fu = bJ
	goto gw
bg:
	w9 = Fn3705(m, cI)
	a = m.M
	jq = w9
	goto gA
gy:
	cI = base.F64_convert_i32_s(fv)
	goto gz
gC:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[74]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(jr<<1)+uint32(_consts[5]))))
	fw = jr * 12
	aD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[6])))
	xb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[7])))
	if uint32(xb) <= uint32(aD) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[6]))) = aD + dC
	xc = 0
	xd = *(*int32)(unsafe.Add(a, _consts[8]))
	xe = 254
	*(*uint8)(unsafe.Add(a, uint32(xd+int32(uint32(aD)>>4)))) = uint8(xe)
	if dC == xc {
		bK = aD
		goto H
	}
	xf = 0
	xg = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, xg+aD, xf, dC)
	bK = aD
	goto H
gX:
	xh = Fn3718(m, dC, 0)
	a = m.M
	bK = xh
	goto H
gD:
	fx = bK
	goto gE
gF:
	jL = b + 848
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[68]))
	jM = xQ + 1
	fE = *(*int32)(unsafe.Add(a, _consts[69]))
	if jM <= fE {
		goto gY
	}
	if fE != 0 {
		goto gZ
	}
	cL = float64(4096)
g0:
	if base.F64_gt(cL, float64(-2.147483649e+09)) == 0 {
		goto bn
	}
	if base.F64_lt(cL, float64(2.147483648e+09)) == 0 {
		goto bn
	}
	jN = base.I32_trunc_sat_f64_s(cL)
g1:
	x = jN
g2:
	if x < jM {
		x = x << 1
		goto g2
	}
	if uint32(x) < 8193 {
		goto g3
	}
	xS = Fn3718(m, x, 0)
	a = m.M
	bN = xS
K:
	jP = 2147483647
	if uint32(bN) < uint32(jP) {
		goto g4
	}
	fG = jP
g5:
	vT = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vT, float64(0)) != 0 {
		goto bo
	}
	x0 = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[68]))
	if jQ == x0 {
		goto bo
	}
	jR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, jR+fG, jR+base.I32_trunc_sat_f64_u(vT), jQ)
bo:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	x1 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fG)
	*(*int32)(unsafe.Add(a, _consts[69])) = x
gY:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = uc
	*(*int64)(unsafe.Add(a, uint32(jL))) = uc
	x2 = 0
	OF = *(*float64)(unsafe.Add(a, _consts[67]))
	x3 = *(*int32)(unsafe.Add(a, _consts[68]))
	x4 = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OF)+x3))) = uint8(x4)
	jS = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = jS + 1
	jT = b + 848
	jU = jS + 5
	fH = *(*int32)(unsafe.Add(a, _consts[69]))
	if jU <= fH {
		goto g6
	}
	if fH != 0 {
		goto g7
	}
	cM = float64(4096)
g8:
	if base.F64_gt(cM, float64(-2.147483649e+09)) == 0 {
		goto bp
	}
	if base.F64_lt(cM, float64(2.147483648e+09)) == 0 {
		goto bp
	}
	jV = base.I32_trunc_sat_f64_s(cM)
g9:
	y = jV
ha:
	if y < jU {
		y = y << 1
		goto ha
	}
	if uint32(y) < 8193 {
		goto hb
	}
	x6 = Fn3718(m, y, 0)
	a = m.M
	bO = x6
L:
	jX = 2147483647
	if uint32(bO) < uint32(jX) {
		goto hc
	}
	fJ = jX
hd:
	vU = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vU, float64(0)) != 0 {
		goto bq
	}
	ye = 0
	jY = *(*int32)(unsafe.Add(a, _consts[68]))
	if jY == ye {
		goto bq
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, jZ+fJ, jZ+base.I32_trunc_sat_f64_u(vU), jY)
bq:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	yf = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fJ)
	*(*int32)(unsafe.Add(a, _consts[69])) = y
g6:
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(jT)+8)) = ud
	*(*int64)(unsafe.Add(a, uint32(jT))) = ud
	yg = 0
	OG = *(*float64)(unsafe.Add(a, _consts[67]))
	yh = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OG)+yh))) = bI
	yi = *(*int32)(unsafe.Add(a, _consts[68]))
	fK = yi + 4
	goto bi
bj:
	xp = Fn3705(m, cJ)
	a = m.M
	jx = xp
	goto gJ
gH:
	cJ = base.F64_convert_i32_s(fy)
	goto gI
gL:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[74]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(jy<<1)+uint32(_consts[5]))))
	fz = jy * 12
	aE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[6])))
	xr = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[7])))
	if uint32(xr) <= uint32(aE) {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[6]))) = aE + dD
	xs = 0
	xt = *(*int32)(unsafe.Add(a, _consts[8]))
	xu = 254
	*(*uint8)(unsafe.Add(a, uint32(xt+int32(uint32(aE)>>4)))) = uint8(xu)
	if dD == xs {
		bL = aE
		goto I
	}
	xv = 0
	xw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, xw+aE, xv, dD)
	bL = aE
	goto I
he:
	xx = Fn3718(m, dD, 0)
	a = m.M
	bL = xx
	goto I
gM:
	fA = bL
	goto gN
bl:
	xD = Fn3705(m, cK)
	a = m.M
	jF = xD
	goto gR
gP:
	cK = base.F64_convert_i32_s(fB)
	goto gQ
gT:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[74]))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[5]))))
	fC = jG * 12
	aF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[6])))
	xF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[7])))
	if uint32(xF) <= uint32(aF) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[6]))) = aF + dE
	xG = 0
	xH = *(*int32)(unsafe.Add(a, _consts[8]))
	xI = 254
	*(*uint8)(unsafe.Add(a, uint32(xH+int32(uint32(aF)>>4)))) = uint8(xI)
	if dE == xG {
		bM = aF
		goto J
	}
	xJ = 0
	xK = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, xK+aF, xJ, dE)
	bM = aF
	goto J
hf:
	xL = Fn3718(m, dE, 0)
	a = m.M
	bM = xL
	goto J
gU:
	fD = bM
	goto gV
bn:
	xR = Fn3705(m, cL)
	a = m.M
	jN = xR
	goto g1
gZ:
	cL = base.F64_convert_i32_s(fE)
	goto g0
g3:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[74]))))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1)+uint32(_consts[5]))))
	fF = jO * 12
	aG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[6])))
	xT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[7])))
	if uint32(xT) <= uint32(aG) {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[6]))) = aG + dF
	xU = 0
	xV = *(*int32)(unsafe.Add(a, _consts[8]))
	xW = 254
	*(*uint8)(unsafe.Add(a, uint32(xV+int32(uint32(aG)>>4)))) = uint8(xW)
	if dF == xU {
		bN = aG
		goto K
	}
	xX = 0
	xY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, xY+aG, xX, dF)
	bN = aG
	goto K
hg:
	xZ = Fn3718(m, dF, 0)
	a = m.M
	bN = xZ
	goto K
g4:
	fG = bN
	goto g5
bp:
	x5 = Fn3705(m, cM)
	a = m.M
	jV = x5
	goto g9
g7:
	cM = base.F64_convert_i32_s(fH)
	goto g8
hb:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[74]))))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(jW<<1)+uint32(_consts[5]))))
	fI = jW * 12
	aH = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[6])))
	x7 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[7])))
	if uint32(x7) <= uint32(aH) {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[6]))) = aH + dG
	x8 = 0
	x9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ya = 254
	*(*uint8)(unsafe.Add(a, uint32(x9+int32(uint32(aH)>>4)))) = uint8(ya)
	if dG == x8 {
		bO = aH
		goto L
	}
	yb = 0
	yc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, yc+aH, yb, dG)
	bO = aH
	goto L
hh:
	yd = Fn3718(m, dG, 0)
	a = m.M
	bO = yd
	goto L
hc:
	fJ = bO
	goto hd
fW:
	OI = *(*float64)(unsafe.Add(a, _consts[66]))
	dK = base.I32_trunc_sat_f64_u(OI)
	j7 = c + dK
	fO = dH << 3
	j8 = j7 + fO
	yA = *(*int32)(unsafe.Add(a, uint32(j8)))
	yB = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	if yA != yB {
		dL = dK
		goto D
	}
	j9 = fO + 8
	ka = j7 + j9
	yC = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if yC != kb {
		dL = dK
		goto D
	}
	if 55295 < kb {
		dL = dK
		goto D
	}
	kc = b + 848
	yD = 3
	yE = 0
	yF = m.G0
	kd = 16
	fP = yF - kd
	m.G0 = fP
	ke = 1
	Fn1609(m, fP, ke)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, _consts[1]))
	OJ = *(*float64)(unsafe.Add(a, _consts[67]))
	yH = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(yG+base.I32_trunc_sat_f64_u(OJ)+yH))) = uint8(yD)
	uf = 0
	*(*int64)(unsafe.Add(a, uint32(kc))) = uf
	*(*int64)(unsafe.Add(a, uint32(kc)+8)) = uf
	yI = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = yI + ke
	m.G0 = fP + kd
	kf = b + 848
	yJ = 0
	OK = *(*float64)(unsafe.Add(a, _consts[66]))
	yK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OK)+fO)))
	yL = m.G0
	kg = 16
	fQ = yL - kg
	m.G0 = fQ
	kh = 2
	Fn1609(m, fQ, kh)
	a = m.M
	ug = 0
	*(*int64)(unsafe.Add(a, uint32(kf))) = ug
	*(*int64)(unsafe.Add(a, uint32(kf)+8)) = ug
	ki = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ki + kh
	yM = *(*int32)(unsafe.Add(a, _consts[1]))
	OL = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(ki+(yM+base.I32_trunc_sat_f64_u(OL))))) = uint16(yK)
	m.G0 = fQ + kg
	kj = b + 848
	yN = 0
	OM = *(*float64)(unsafe.Add(a, _consts[66]))
	yO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OM)+j9)))
	yP = m.G0
	kk = 16
	fR = yP - kk
	m.G0 = fR
	kl = 2
	Fn1609(m, fR, kl)
	a = m.M
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(kj))) = uh
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = uh
	km = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = km + kl
	yQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ON = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(km+(yQ+base.I32_trunc_sat_f64_u(ON))))) = uint16(yO)
	m.G0 = fR + kk
	goto a
fV:
	j0 = b + 848
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[68]))
	j1 = yk + 1
	fL = *(*int32)(unsafe.Add(a, _consts[69]))
	if j1 <= fL {
		goto hi
	}
	if fL != 0 {
		goto hj
	}
	cN = float64(4096)
hk:
	if base.F64_gt(cN, float64(-2.147483649e+09)) == 0 {
		goto br
	}
	if base.F64_lt(cN, float64(2.147483648e+09)) == 0 {
		goto br
	}
	j2 = base.I32_trunc_sat_f64_s(cN)
hl:
	z = j2
hm:
	if z < j1 {
		z = z << 1
		goto hm
	}
	if uint32(z) < 8193 {
		goto hn
	}
	ym = Fn3718(m, z, 0)
	a = m.M
	bP = ym
M:
	j4 = 2147483647
	if uint32(bP) < uint32(j4) {
		goto ho
	}
	fN = j4
hp:
	vV = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(vV, float64(0)) != 0 {
		goto bs
	}
	yu = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[68]))
	if j5 == yu {
		goto bs
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, j6+fN, j6+base.I32_trunc_sat_f64_u(vV), j5)
bs:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	yv = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(fN)
	*(*int32)(unsafe.Add(a, _consts[69])) = z
hi:
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(j0))) = ue
	yw = 0
	OH = *(*float64)(unsafe.Add(a, _consts[67]))
	yx = *(*int32)(unsafe.Add(a, _consts[68]))
	yy = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OH)+yx))) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = yz + 1
	goto a
br:
	yl = Fn3705(m, cN)
	a = m.M
	j2 = yl
	goto hl
hj:
	cN = base.F64_convert_i32_s(fL)
	goto hk
hn:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[74]))))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(j3<<1)+uint32(_consts[5]))))
	fM = j3 * 12
	aI = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[6])))
	yn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[7])))
	if uint32(yn) <= uint32(aI) {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[6]))) = aI + dJ
	yo = 0
	yp = *(*int32)(unsafe.Add(a, _consts[8]))
	yq = 254
	*(*uint8)(unsafe.Add(a, uint32(yp+int32(uint32(aI)>>4)))) = uint8(yq)
	if dJ == yo {
		bP = aI
		goto M
	}
	yr = 0
	ys = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ys+aI, yr, dJ)
	bP = aI
	goto M
hq:
	yt = Fn3718(m, dJ, 0)
	a = m.M
	bP = yt
	goto M
ho:
	fN = bP
	goto hp
fX:
	kO = b + 848
	zp = 0
	zq = *(*int32)(unsafe.Add(a, _consts[68]))
	kP = zq + 1
	f1 = *(*int32)(unsafe.Add(a, _consts[69]))
	if kP <= f1 {
		goto hr
	}
	if f1 != 0 {
		goto hs
	}
	cQ = float64(4096)
ht:
	if base.F64_gt(cQ, float64(-2.147483649e+09)) == 0 {
		goto bt
	}
	if base.F64_lt(cQ, float64(2.147483648e+09)) == 0 {
		goto bt
	}
	kQ = base.I32_trunc_sat_f64_s(cQ)
hu:
	C = kQ
hv:
	if C < kP {
		C = C << 1
		goto hv
	}
	if uint32(C) < 8193 {
		goto hw
	}
	zs = Fn3718(m, C, 0)
	a = m.M
	bT = zs
N:
	kS = 2147483647
	if uint32(bT) < uint32(kS) {
		goto hx
	}
	f3 = kS
hy:
	v0 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v0, float64(0)) != 0 {
		goto bu
	}
	zA = 0
	kT = *(*int32)(unsafe.Add(a, _consts[68]))
	if kT == zA {
		goto bu
	}
	kU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, kU+f3, kU+base.I32_trunc_sat_f64_u(v0), kT)
bu:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	zB = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(f3)
	*(*int32)(unsafe.Add(a, _consts[69])) = C
hr:
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(kO)+8)) = uk
	*(*int64)(unsafe.Add(a, uint32(kO))) = uk
	zC = 0
	OT = *(*float64)(unsafe.Add(a, _consts[67]))
	zD = *(*int32)(unsafe.Add(a, _consts[68]))
	zE = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OT)+zD))) = uint8(zE)
	zF = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = zF + 1
	Fn1743(m, b+848, dH, dI)
	a = m.M
	goto a
ba:
	yU = Fn3705(m, cO)
	a = m.M
	kq = yU
	goto f1
fZ:
	cO = base.F64_convert_i32_s(fS)
	goto f0
f3:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[74]))))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(kr<<1)+uint32(_consts[5]))))
	fT = kr * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[6])))
	yW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[7])))
	if uint32(yW) <= uint32(aJ) {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[6]))) = aJ + dM
	yX = 0
	yY = *(*int32)(unsafe.Add(a, _consts[8]))
	yZ = 254
	*(*uint8)(unsafe.Add(a, uint32(yY+int32(uint32(aJ)>>4)))) = uint8(yZ)
	if dM == yX {
		bQ = aJ
		goto E
	}
	y0 = 0
	y1 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, y1+aJ, y0, dM)
	bQ = aJ
	goto E
hz:
	y2 = Fn3718(m, dM, 0)
	a = m.M
	bQ = y2
	goto E
f4:
	fU = bQ
	goto f5
bc:
	y8 = Fn3705(m, cP)
	a = m.M
	ky = y8
	goto f9
f7:
	cP = base.F64_convert_i32_s(fW)
	goto f8
gb:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[74]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(kz<<1)+uint32(_consts[5]))))
	fX = kz * 12
	aK = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[6])))
	za = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[7])))
	if uint32(za) <= uint32(aK) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[6]))) = aK + dN
	zb = 0
	zc = *(*int32)(unsafe.Add(a, _consts[8]))
	zd = 254
	*(*uint8)(unsafe.Add(a, uint32(zc+int32(uint32(aK)>>4)))) = uint8(zd)
	if dN == zb {
		bR = aK
		goto F
	}
	ze = 0
	zf = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, zf+aK, ze, dN)
	bR = aK
	goto F
hA:
	zg = Fn3718(m, dN, 0)
	a = m.M
	bR = zg
	goto F
gc:
	fY = bR
	goto gd
gh:
	kJ = kH
	goto gi
gj:
	fZ = 2147483647
	goto gk
gl:
	f0 = 2147483647
	goto gm
bt:
	zr = Fn3705(m, cQ)
	a = m.M
	kQ = zr
	goto hu
hs:
	cQ = base.F64_convert_i32_s(f1)
	goto ht
hw:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[74]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(kR<<1)+uint32(_consts[5]))))
	f2 = kR * 12
	aL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[6])))
	zt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[7])))
	if uint32(zt) <= uint32(aL) {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[6]))) = aL + dQ
	zu = 0
	zv = *(*int32)(unsafe.Add(a, _consts[8]))
	zw = 254
	*(*uint8)(unsafe.Add(a, uint32(zv+int32(uint32(aL)>>4)))) = uint8(zw)
	if dQ == zu {
		bT = aL
		goto N
	}
	zx = 0
	zy = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, zy+aL, zx, dQ)
	bT = aL
	goto N
hB:
	zz = Fn3718(m, dQ, 0)
	a = m.M
	bT = zz
	goto N
hx:
	f3 = bT
	goto hy
a8:
	zI = Fn3705(m, cR)
	a = m.M
	kX = zI
	goto fQ
fO:
	cR = base.F64_convert_i32_s(f4)
	goto fP
fS:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[74]))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<1)+uint32(_consts[5]))))
	f5 = kY * 12
	aM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[6])))
	zK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[7])))
	if uint32(zK) <= uint32(aM) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[6]))) = aM + dR
	zL = 0
	zM = *(*int32)(unsafe.Add(a, _consts[8]))
	zN = 254
	*(*uint8)(unsafe.Add(a, uint32(zM+int32(uint32(aM)>>4)))) = uint8(zN)
	if dR == zL {
		bU = aM
		goto C
	}
	zO = 0
	zP = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, zP+aM, zO, dR)
	bU = aM
	goto C
hC:
	zQ = Fn3718(m, dR, 0)
	a = m.M
	bU = zQ
	goto C
fT:
	f6 = bU
	goto fU
fC:
	v2 = float64(34)
	goto fD
a5:
	if base.F64_lt(bB, float64(0)) != 0 {
		goto hD
	}
	k3 = 2147483647
hE:
	if base.F64_ne(bB, bB) != 0 {
		goto hF
	}
	k4 = k3
hG:
	k5 = k4
	goto fE
hD:
	k3 = -2147483648
	goto hE
hF:
	k4 = 0
	goto hG
a6:
	zZ = Fn3705(m, cS)
	a = m.M
	k8 = zZ
	goto fI
fG:
	cS = base.F64_convert_i32_s(f7)
	goto fH
fK:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[74]))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(k9<<1)+uint32(_consts[5]))))
	f8 = k9 * 12
	aN = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[6])))
	z1 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[7])))
	if uint32(z1) <= uint32(aN) {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[6]))) = aN + dS
	z2 = 0
	z3 = *(*int32)(unsafe.Add(a, _consts[8]))
	z4 = 254
	*(*uint8)(unsafe.Add(a, uint32(z3+int32(uint32(aN)>>4)))) = uint8(z4)
	if dS == z2 {
		bV = aN
		goto B
	}
	z5 = 0
	z6 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, z6+aN, z5, dS)
	bV = aN
	goto B
hH:
	z7 = Fn3718(m, dS, 0)
	a = m.M
	bV = z7
	goto B
fL:
	f9 = bV
	goto fM
eU:
	A9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lP = b + 848
	Ba = 0
	Bb = *(*int32)(unsafe.Add(a, _consts[68]))
	lQ = Bb + 1
	gm = *(*int32)(unsafe.Add(a, _consts[69]))
	if lQ <= gm {
		goto hI
	}
	if gm != 0 {
		goto hJ
	}
	cW = float64(4096)
hK:
	if base.F64_gt(cW, float64(-2.147483649e+09)) == 0 {
		goto bv
	}
	if base.F64_lt(cW, float64(2.147483648e+09)) == 0 {
		goto bv
	}
	lR = base.I32_trunc_sat_f64_s(cW)
hL:
	I = lR
hM:
	if I < lQ {
		I = I << 1
		goto hM
	}
	if uint32(I) < 8193 {
		goto hN
	}
	Bd = Fn3718(m, I, 0)
	a = m.M
	b0 = Bd
O:
	lT = 2147483647
	if uint32(b0) < uint32(lT) {
		goto hO
	}
	gp = lT
hP:
	v8 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v8, float64(0)) != 0 {
		goto bw
	}
	Bl = 0
	lU = *(*int32)(unsafe.Add(a, _consts[68]))
	if lU == Bl {
		goto bw
	}
	lV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, lV+gp, lV+base.I32_trunc_sat_f64_u(v8), lU)
bw:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Bm = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gp)
	*(*int32)(unsafe.Add(a, _consts[69])) = I
hI:
	us = 0
	*(*int64)(unsafe.Add(a, uint32(lP)+8)) = us
	*(*int64)(unsafe.Add(a, uint32(lP))) = us
	Bn = 0
	O3 = *(*float64)(unsafe.Add(a, _consts[67]))
	Bo = *(*int32)(unsafe.Add(a, _consts[68]))
	if A9 != 0 {
		goto hQ
	}
	lW = 20
hR:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O3)+Bo))) = uint8(lW)
	Bp = 0
	lX = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = lX + 1
	lY = b + 848
	lZ = lX + 3
	gq = *(*int32)(unsafe.Add(a, _consts[69]))
	if lZ <= gq {
		goto hS
	}
	if gq != 0 {
		goto hT
	}
	cX = float64(4096)
hU:
	if base.F64_gt(cX, float64(-2.147483649e+09)) == 0 {
		goto bx
	}
	if base.F64_lt(cX, float64(2.147483648e+09)) == 0 {
		goto bx
	}
	l3 = base.I32_trunc_sat_f64_s(cX)
hV:
	J = l3
hW:
	if J < lZ {
		J = J << 1
		goto hW
	}
	if uint32(J) < 8193 {
		goto hX
	}
	Br = Fn3718(m, J, 0)
	a = m.M
	b1 = Br
P:
	l5 = 2147483647
	if uint32(b1) < uint32(l5) {
		goto hY
	}
	gs = l5
hZ:
	v9 = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(v9, float64(0)) != 0 {
		goto by
	}
	Bz = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[68]))
	if l6 == Bz {
		goto by
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, l7+gs, l7+base.I32_trunc_sat_f64_u(v9), l6)
by:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	BA = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(gs)
	*(*int32)(unsafe.Add(a, _consts[69])) = J
hS:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(lY)+8)) = ut
	*(*int64)(unsafe.Add(a, uint32(lY))) = ut
	BB = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = l8 + 2
	O4 = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(l8+(c+base.I32_trunc_sat_f64_u(O4))))) = uint16(dT)
	goto a
eW:
	le = -1
	goto eX
bz:
	OX = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bC = OX
	goto f
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i7
	un = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = un
	NL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = NM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = un
	NN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = NN
	Fn1770(m, b+848, b+320, b+304)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto b
	}
	goto bz
eY:
	if bz&4398046511104 != 0 {
		lf = b + 848
		*(*int64)(unsafe.Add(a, uint32(lf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
		goto bz
	}
	bC = base.F64_convert_i32_u(base.I32_wrap_i64(bz))
	goto f
b:
	return
aX:
	Al = Fn3705(m, cT)
	a = m.M
	lj = Al
	goto e2
e0:
	cT = base.F64_convert_i32_s(gb)
	goto e1
e4:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[74]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(lk<<1)+uint32(_consts[5]))))
	gc = lk * 12
	aP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[6])))
	An = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[7])))
	if uint32(An) <= uint32(aP) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[6]))) = aP + dU
	Ao = 0
	Ap = *(*int32)(unsafe.Add(a, _consts[8]))
	Aq = 254
	*(*uint8)(unsafe.Add(a, uint32(Ap+int32(uint32(aP)>>4)))) = uint8(Aq)
	if dU == Ao {
		bW = aP
		goto y
	}
	Ar = 0
	As = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, As+aP, Ar, dU)
	bW = aP
	goto y
h0:
	At = Fn3718(m, dU, 0)
	a = m.M
	bW = At
	goto y
e5:
	gd = bW
	goto e6
e7:
	lo = 39
	goto e8
fa:
	lp = -2147483648
	goto fb
fc:
	lq = 0
	goto fd
aZ:
	AC = Fn3705(m, cU)
	a = m.M
	lu = AC
	goto fh
ff:
	cU = base.F64_convert_i32_s(gf)
	goto fg
fj:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[74]))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(lv<<1)+uint32(_consts[5]))))
	gg = lv * 12
	aR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[6])))
	AE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[7])))
	if uint32(AE) <= uint32(aR) {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[6]))) = aR + dV
	AF = 0
	AG = *(*int32)(unsafe.Add(a, _consts[8]))
	AH = 254
	*(*uint8)(unsafe.Add(a, uint32(AG+int32(uint32(aR)>>4)))) = uint8(AH)
	if dV == AF {
		bX = aR
		goto z
	}
	AI = 0
	AJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, AJ+aR, AI, dV)
	bX = aR
	goto z
h1:
	AK = Fn3718(m, dV, 0)
	a = m.M
	bX = AK
	goto z
fk:
	gh = bX
	goto fl
fo:
	lA = -1
	goto fp
bA:
	O1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	n = O1
	goto g
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fm
	uq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uq
	NO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = NP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = uq
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = NQ
	Fn1770(m, b+848, b+288, b+272)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto b
	}
	goto bA
fq:
	if bA&4398046511104 != 0 {
		lB = b + 848
		*(*int64)(unsafe.Add(a, uint32(lB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
		goto bA
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(bA))
	goto g
a2:
	if base.F64_lt(n, float64(0)) != 0 {
		goto h2
	}
	lC = 2147483647
h3:
	if base.F64_ne(n, n) != 0 {
		goto h4
	}
	lD = lC
h5:
	lE = lD
	goto fr
h2:
	lC = -2147483648
	goto h3
h4:
	lD = 0
	goto h5
a3:
	AV = Fn3705(m, cV)
	a = m.M
	lH = AV
	goto fv
ft:
	cV = base.F64_convert_i32_s(gi)
	goto fu
fx:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[74]))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(lI<<1)+uint32(_consts[5]))))
	gj = lI * 12
	aT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[6])))
	AX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[7])))
	if uint32(AX) <= uint32(aT) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[6]))) = aT + dW
	AY = 0
	AZ = *(*int32)(unsafe.Add(a, _consts[8]))
	A0 = 254
	*(*uint8)(unsafe.Add(a, uint32(AZ+int32(uint32(aT)>>4)))) = uint8(A0)
	if dW == AY {
		bZ = aT
		goto A
	}
	A1 = 0
	A2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, A2+aT, A1, dW)
	bZ = aT
	goto A
h6:
	A3 = Fn3718(m, dW, 0)
	a = m.M
	bZ = A3
	goto A
fy:
	gk = bZ
	goto fz
fA:
	gl = 2147483647
	goto fB
bv:
	Bc = Fn3705(m, cW)
	a = m.M
	lR = Bc
	goto hL
hJ:
	cW = base.F64_convert_i32_s(gm)
	goto hK
hN:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[74]))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(lS<<1)+uint32(_consts[5]))))
	gn = lS * 12
	aU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[6])))
	Be = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[7])))
	if uint32(Be) <= uint32(aU) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[6]))) = aU + dX
	Bf = 0
	Bg = *(*int32)(unsafe.Add(a, _consts[8]))
	Bh = 254
	*(*uint8)(unsafe.Add(a, uint32(Bg+int32(uint32(aU)>>4)))) = uint8(Bh)
	if dX == Bf {
		b0 = aU
		goto O
	}
	Bi = 0
	Bj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Bj+aU, Bi, dX)
	b0 = aU
	goto O
h7:
	Bk = Fn3718(m, dX, 0)
	a = m.M
	b0 = Bk
	goto O
hO:
	gp = b0
	goto hP
hQ:
	lW = 38
	goto hR
bx:
	Bq = Fn3705(m, cX)
	a = m.M
	l3 = Bq
	goto hV
hT:
	cX = base.F64_convert_i32_s(gq)
	goto hU
hX:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[74]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1)+uint32(_consts[5]))))
	gr = l4 * 12
	aV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[6])))
	Bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[7])))
	if uint32(Bs) <= uint32(aV) {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[6]))) = aV + dY
	Bt = 0
	Bu = *(*int32)(unsafe.Add(a, _consts[8]))
	Bv = 254
	*(*uint8)(unsafe.Add(a, uint32(Bu+int32(uint32(aV)>>4)))) = uint8(Bv)
	if dY == Bt {
		b1 = aV
		goto P
	}
	Bw = 0
	Bx = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Bx+aV, Bw, dY)
	b1 = aV
	goto P
h8:
	By = Fn3718(m, dY, 0)
	a = m.M
	b1 = By
	goto P
hY:
	gs = b1
	goto hZ
aK:
	BE = Fn3705(m, cY)
	a = m.M
	mc = BE
	goto ea
d8:
	cY = base.F64_convert_i32_s(gt)
	goto d9
ec:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[74]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(md<<1)+uint32(_consts[5]))))
	gu = md * 12
	aW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[6])))
	BG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[7])))
	if uint32(BG) <= uint32(aW) {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[6]))) = aW + dZ
	BH = 0
	BI = *(*int32)(unsafe.Add(a, _consts[8]))
	BJ = 254
	*(*uint8)(unsafe.Add(a, uint32(BI+int32(uint32(aW)>>4)))) = uint8(BJ)
	if dZ == BH {
		b2 = aW
		goto s
	}
	BK = 0
	BL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, BL+aW, BK, dZ)
	b2 = aW
	goto s
h9:
	BM = Fn3718(m, dZ, 0)
	a = m.M
	b2 = BM
	goto s
ed:
	gv = b2
	goto ee
aM:
	BS = Fn3705(m, cZ)
	a = m.M
	mk = BS
	goto ei
eg:
	cZ = base.F64_convert_i32_s(gw)
	goto eh
ek:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[74]))))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(ml<<1)+uint32(_consts[5]))))
	gx = ml * 12
	aX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[6])))
	BU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[7])))
	if uint32(BU) <= uint32(aX) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[6]))) = aX + d0
	BV = 0
	BW = *(*int32)(unsafe.Add(a, _consts[8]))
	BX = 254
	*(*uint8)(unsafe.Add(a, uint32(BW+int32(uint32(aX)>>4)))) = uint8(BX)
	if d0 == BV {
		b3 = aX
		goto t
	}
	BY = 0
	BZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, BZ+aX, BY, d0)
	b3 = aX
	goto t
ia:
	B0 = Fn3718(m, d0, 0)
	a = m.M
	b3 = B0
	goto t
el:
	gy = b3
	goto em
aO:
	B5 = Fn3705(m, c0)
	a = m.M
	ms = B5
	goto eq
eo:
	c0 = base.F64_convert_i32_s(gz)
	goto ep
es:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[74]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(mt<<1)+uint32(_consts[5]))))
	gA = mt * 12
	aY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[6])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[7])))
	if uint32(B7) <= uint32(aY) {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[6]))) = aY + d1
	B8 = 0
	B9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Ca = 254
	*(*uint8)(unsafe.Add(a, uint32(B9+int32(uint32(aY)>>4)))) = uint8(Ca)
	if d1 == B8 {
		b4 = aY
		goto u
	}
	Cb = 0
	Cc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Cc+aY, Cb, d1)
	b4 = aY
	goto u
ib:
	Cd = Fn3718(m, d1, 0)
	a = m.M
	b4 = Cd
	goto u
et:
	gB = b4
	goto eu
aQ:
	Cm = Fn3705(m, c1)
	a = m.M
	mA = Cm
	goto ez
ex:
	c1 = base.F64_convert_i32_s(gC)
	goto ey
eB:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[74]))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(mB<<1)+uint32(_consts[5]))))
	gD = mB * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[6])))
	Co = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[7])))
	if uint32(Co) <= uint32(aZ) {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[6]))) = aZ + d2
	Cp = 0
	Cq = *(*int32)(unsafe.Add(a, _consts[8]))
	Cr = 254
	*(*uint8)(unsafe.Add(a, uint32(Cq+int32(uint32(aZ)>>4)))) = uint8(Cr)
	if d2 == Cp {
		b5 = aZ
		goto v
	}
	Cs = 0
	Ct = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Ct+aZ, Cs, d2)
	b5 = aZ
	goto v
ic:
	Cu = Fn3718(m, d2, 0)
	a = m.M
	b5 = Cu
	goto v
eC:
	gE = b5
	goto eD
aS:
	CA = Fn3705(m, c2)
	a = m.M
	mI = CA
	goto eH
eF:
	c2 = base.F64_convert_i32_s(gF)
	goto eG
eJ:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[74]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(mJ<<1)+uint32(_consts[5]))))
	gG = mJ * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[6])))
	CC = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[7])))
	if uint32(CC) <= uint32(a0) {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[6]))) = a0 + d3
	CD = 0
	CE = *(*int32)(unsafe.Add(a, _consts[8]))
	CF = 254
	*(*uint8)(unsafe.Add(a, uint32(CE+int32(uint32(a0)>>4)))) = uint8(CF)
	if d3 == CD {
		b6 = a0
		goto w
	}
	CG = 0
	CH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, CH+a0, CG, d3)
	b6 = a0
	goto w
id:
	CI = Fn3718(m, d3, 0)
	a = m.M
	b6 = CI
	goto w
eK:
	gH = b6
	goto eL
aU:
	CN = Fn3705(m, c3)
	a = m.M
	mQ = CN
	goto eP
eN:
	c3 = base.F64_convert_i32_s(gI)
	goto eO
eR:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[74]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(mR<<1)+uint32(_consts[5]))))
	gJ = mR * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[6])))
	CP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[7])))
	if uint32(CP) <= uint32(a1) {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[6]))) = a1 + d4
	CQ = 0
	CR = *(*int32)(unsafe.Add(a, _consts[8]))
	CS = 254
	*(*uint8)(unsafe.Add(a, uint32(CR+int32(uint32(a1)>>4)))) = uint8(CS)
	if d4 == CQ {
		b7 = a1
		goto x
	}
	CT = 0
	CU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, CU+a1, CT, d4)
	b7 = a1
	goto x
ie:
	CV = Fn3718(m, d4, 0)
	a = m.M
	b7 = CV
	goto x
eS:
	gK = b7
	goto eT
ay:
	if base.F64_lt(bD, float64(0)) != 0 {
		goto ig
	}
	mY = 2147483647
ih:
	if base.F64_ne(bD, bD) != 0 {
		goto ii
	}
	mZ = mY
ij:
	d5 = mZ
	goto do
ig:
	mY = -2147483648
	goto ih
ii:
	mZ = 0
	goto ij
az:
	C6 = Fn3705(m, c4)
	a = m.M
	m2 = C6
	goto ds
dq:
	c4 = base.F64_convert_i32_s(gL)
	goto dr
du:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[74]))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(m3<<1)+uint32(_consts[5]))))
	gM = m3 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[6])))
	C8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[7])))
	if uint32(C8) <= uint32(a2) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[6]))) = a2 + d6
	C9 = 0
	Da = *(*int32)(unsafe.Add(a, _consts[8]))
	Db = 254
	*(*uint8)(unsafe.Add(a, uint32(Da+int32(uint32(a2)>>4)))) = uint8(Db)
	if d6 == C9 {
		b8 = a2
		goto n
	}
	Dc = 0
	Dd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Dd+a2, Dc, d6)
	b8 = a2
	goto n
ik:
	De = Fn3718(m, d6, 0)
	a = m.M
	b8 = De
	goto n
dv:
	gN = b8
	goto dw
aB:
	Dk = Fn3705(m, c5)
	a = m.M
	na = Dk
	goto dA
dy:
	c5 = base.F64_convert_i32_s(gO)
	goto dz
dC:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[74]))))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(nb<<1)+uint32(_consts[5]))))
	gP = nb * 12
	a3 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[6])))
	Dm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[7])))
	if uint32(Dm) <= uint32(a3) {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[6]))) = a3 + d7
	Dn = 0
	Do = *(*int32)(unsafe.Add(a, _consts[8]))
	Dp = 254
	*(*uint8)(unsafe.Add(a, uint32(Do+int32(uint32(a3)>>4)))) = uint8(Dp)
	if d7 == Dn {
		b9 = a3
		goto o
	}
	Dq = 0
	Dr = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Dr+a3, Dq, d7)
	b9 = a3
	goto o
il:
	Ds = Fn3718(m, d7, 0)
	a = m.M
	b9 = Ds
	goto o
dD:
	gQ = b9
	goto dE
aD:
	Dy = Fn3705(m, c6)
	a = m.M
	nj = Dy
	goto dI
dG:
	c6 = base.F64_convert_i32_s(gR)
	goto dH
dK:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[74]))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(nk<<1)+uint32(_consts[5]))))
	gS = nk * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[6])))
	DA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[7])))
	if uint32(DA) <= uint32(a4) {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[6]))) = a4 + d8
	DB = 0
	DC = *(*int32)(unsafe.Add(a, _consts[8]))
	DD = 254
	*(*uint8)(unsafe.Add(a, uint32(DC+int32(uint32(a4)>>4)))) = uint8(DD)
	if d8 == DB {
		ca = a4
		goto p
	}
	DE = 0
	DF = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, DF+a4, DE, d8)
	ca = a4
	goto p
im:
	DG = Fn3718(m, d8, 0)
	a = m.M
	ca = DG
	goto p
dL:
	gT = ca
	goto dM
aF:
	DN = Fn3705(m, c7)
	a = m.M
	ns = DN
	goto dQ
dO:
	c7 = base.F64_convert_i32_s(gV)
	goto dP
dS:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[74]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<1)+uint32(_consts[5]))))
	gW = nt * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[6])))
	DP = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[7])))
	if uint32(DP) <= uint32(a5) {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[6]))) = a5 + ea
	DQ = 0
	DR = *(*int32)(unsafe.Add(a, _consts[8]))
	DS = 254
	*(*uint8)(unsafe.Add(a, uint32(DR+int32(uint32(a5)>>4)))) = uint8(DS)
	if ea == DQ {
		cb = a5
		goto q
	}
	DT = 0
	DU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, DU+a5, DT, ea)
	cb = a5
	goto q
in:
	DV = Fn3718(m, ea, 0)
	a = m.M
	cb = DV
	goto q
dT:
	gX = cb
	goto dU
aH:
	D4 = Fn3705(m, c8)
	a = m.M
	nA = D4
	goto dZ
dX:
	c8 = base.F64_convert_i32_s(gY)
	goto dY
d1:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[74]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(nB<<1)+uint32(_consts[5]))))
	gZ = nB * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[6])))
	D6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[7])))
	if uint32(D6) <= uint32(a6) {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[6]))) = a6 + eb
	D7 = 0
	D8 = *(*int32)(unsafe.Add(a, _consts[8]))
	D9 = 254
	*(*uint8)(unsafe.Add(a, uint32(D8+int32(uint32(a6)>>4)))) = uint8(D9)
	if eb == D7 {
		cc = a6
		goto r
	}
	Ea = 0
	Eb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Eb+a6, Ea, eb)
	cc = a6
	goto r
io:
	Ec = Fn3718(m, eb, 0)
	a = m.M
	cc = Ec
	goto r
d2:
	g0 = cc
	goto d3
d5:
	nG = -1
	goto d6
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fn
	Ek = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(Ek)
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e7
	NU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = NV
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	NW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = NX
	Fn1775(m, b+816, b+384, b+368, b+352)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto b
	}
	goto a
aw:
	if base.F64_lt(bE, float64(0)) != 0 {
		goto ip
	}
	nI = 2147483647
iq:
	if base.F64_ne(bE, bE) != 0 {
		goto ir
	}
	nJ = nI
is:
	cd = nJ
	goto di
ip:
	nI = -2147483648
	goto iq
ir:
	nJ = 0
	goto is
dj:
	wl = base.F64_convert_i32_s(cd)
	Pn = *(*float64)(unsafe.Add(a, _consts[65]))
	nK = *(*int32)(unsafe.Add(a, uint32(c+ed*24+base.I32_trunc_sat_f64_u(Pn))+16))
	if nK != -1 {
		goto it
	}
	ou = ed
iu:
	Fn1744(m, b+848, ou, j)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
		goto b
	}
	fp = wl
	goto dk
it:
	g1 = nK
	g2 = ed
	ee = g1
	nL = g2
iv:
	Eo = 0
	Po = *(*float64)(unsafe.Add(a, _consts[71]))
	uK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uK
	uL = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = uK
	nM = base.I32_trunc_sat_f64_u(Po)
	Fn3801(m, b+848, nM, b+640)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, uint32(c+nM)))
	bF = base.F64_add(base.F64_convert_i32_u(Ep), float64(-1))
	if base.F64_gt(bF, float64(-2.147483649e+09)) == Eo {
		goto bB
	}
	if base.F64_lt(bF, float64(2.147483648e+09)) == 0 {
		goto bB
	}
	ef = base.I32_trunc_sat_f64_s(bF)
iw:
	nP = b + 848
	Eq = 0
	Er = *(*int32)(unsafe.Add(a, _consts[68]))
	nQ = Er + 1
	g3 = *(*int32)(unsafe.Add(a, _consts[69]))
	if nQ <= g3 {
		goto ix
	}
	if g3 != 0 {
		goto iy
	}
	c9 = float64(4096)
iz:
	if base.F64_gt(c9, float64(-2.147483649e+09)) == 0 {
		goto bC
	}
	if base.F64_lt(c9, float64(2.147483648e+09)) == 0 {
		goto bC
	}
	nR = base.I32_trunc_sat_f64_s(c9)
iA:
	W = nR
iB:
	if W < nQ {
		W = W << 1
		goto iB
	}
	if uint32(W) < 8193 {
		goto iC
	}
	Et = Fn3718(m, W, 0)
	a = m.M
	ce = Et
Q:
	nT = 2147483647
	if uint32(ce) < uint32(nT) {
		goto iD
	}
	g5 = nT
iE:
	wm = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wm, float64(0)) != 0 {
		goto bD
	}
	EB = 0
	nU = *(*int32)(unsafe.Add(a, _consts[68]))
	if nU == EB {
		goto bD
	}
	nV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, nV+g5, nV+base.I32_trunc_sat_f64_u(wm), nU)
bD:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	EC = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(g5)
	*(*int32)(unsafe.Add(a, _consts[69])) = W
ix:
	uM = 0
	*(*int64)(unsafe.Add(a, uint32(nP)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(nP))) = uM
	ED = 0
	Pp = *(*float64)(unsafe.Add(a, _consts[67]))
	EE = *(*int32)(unsafe.Add(a, _consts[68]))
	EF = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pp)+EE))) = uint8(EF)
	g6 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = g6 + 1
	nW = b + 848
	nX = g6 + 5
	g7 = *(*int32)(unsafe.Add(a, _consts[69]))
	if nX <= g7 {
		goto iF
	}
	if g7 != 0 {
		goto iG
	}
	da = float64(4096)
iH:
	if base.F64_gt(da, float64(-2.147483649e+09)) == 0 {
		goto bE
	}
	if base.F64_lt(da, float64(2.147483648e+09)) == 0 {
		goto bE
	}
	nY = base.I32_trunc_sat_f64_s(da)
iI:
	X = nY
iJ:
	if X < nX {
		X = X << 1
		goto iJ
	}
	if uint32(X) < 8193 {
		goto iK
	}
	EH = Fn3718(m, X, 0)
	a = m.M
	cf = EH
R:
	n0 = 2147483647
	if uint32(cf) < uint32(n0) {
		goto iL
	}
	g9 = n0
iM:
	wn = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wn, float64(0)) != 0 {
		goto bF
	}
	EP = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[68]))
	if n1 == EP {
		goto bF
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, n2+g9, n2+base.I32_trunc_sat_f64_u(wn), n1)
bF:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	EQ = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(g9)
	*(*int32)(unsafe.Add(a, _consts[69])) = X
iF:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = uN
	*(*int64)(unsafe.Add(a, uint32(nW))) = uN
	ER = 0
	Pq = *(*float64)(unsafe.Add(a, _consts[67]))
	ES = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pq)+ES))) = g6 + 9
	ET = *(*int32)(unsafe.Add(a, _consts[68]))
	n3 = 4
	n4 = ET + n3
	*(*int32)(unsafe.Add(a, _consts[68])) = n4
	Pr = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(n4)
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e8
	NY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = NY
	ei = b + 848
	n5 = base.I32_trunc_sat_f64_u(Pr)
	Fn3801(m, ei, n5, b+624)
	a = m.M
	fo = base.F64_convert_i32_s(ef)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = NZ
	Fn3801(m, ei, n5, b+608)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[68]))
	n6 = EU + n3
	ha = *(*int32)(unsafe.Add(a, _consts[69]))
	if n6 <= ha {
		goto iN
	}
	if ha != 0 {
		goto iO
	}
	db = float64(4096)
iP:
	if base.F64_gt(db, float64(-2.147483649e+09)) == 0 {
		goto bG
	}
	if base.F64_lt(db, float64(2.147483648e+09)) == 0 {
		goto bG
	}
	n7 = base.I32_trunc_sat_f64_s(db)
iQ:
	Y = n7
iR:
	if Y < n6 {
		Y = Y << 1
		goto iR
	}
	if uint32(Y) < 8193 {
		goto iS
	}
	EW = Fn3718(m, Y, 0)
	a = m.M
	cg = EW
S:
	n9 = 2147483647
	if uint32(cg) < uint32(n9) {
		goto iT
	}
	hc = n9
iU:
	wo = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wo, float64(0)) != 0 {
		goto bH
	}
	E4 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[68]))
	if oa == E4 {
		goto bH
	}
	ob = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ob+hc, ob+base.I32_trunc_sat_f64_u(wo), oa)
bH:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	E5 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(hc)
	*(*int32)(unsafe.Add(a, _consts[69])) = Y
iN:
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(ei))) = uO
	E6 = 0
	Ps = *(*float64)(unsafe.Add(a, _consts[67]))
	E7 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ps)+E7))) = E6
	E8 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = E8 + 4
	Fn1744(m, b+848, nL, j)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto b
	}
	oc = b + 848
	Fa = 0
	Fb = *(*int32)(unsafe.Add(a, _consts[68]))
	od = Fb + 1
	hd = *(*int32)(unsafe.Add(a, _consts[69]))
	if od <= hd {
		goto iV
	}
	if hd != 0 {
		goto iW
	}
	dc = float64(4096)
iX:
	if base.F64_gt(dc, float64(-2.147483649e+09)) == 0 {
		goto bI
	}
	if base.F64_lt(dc, float64(2.147483648e+09)) == 0 {
		goto bI
	}
	oe = base.I32_trunc_sat_f64_s(dc)
iY:
	Z = oe
iZ:
	if Z < od {
		Z = Z << 1
		goto iZ
	}
	if uint32(Z) < 8193 {
		goto i0
	}
	Fd = Fn3718(m, Z, 0)
	a = m.M
	ch = Fd
T:
	og = 2147483647
	if uint32(ch) < uint32(og) {
		goto i1
	}
	hf = og
i2:
	wp = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wp, float64(0)) != 0 {
		goto bJ
	}
	Fl = 0
	oh = *(*int32)(unsafe.Add(a, _consts[68]))
	if oh == Fl {
		goto bJ
	}
	oi = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, oi+hf, oi+base.I32_trunc_sat_f64_u(wp), oh)
bJ:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Fm = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(hf)
	*(*int32)(unsafe.Add(a, _consts[69])) = Z
iV:
	uP = 0
	*(*int64)(unsafe.Add(a, uint32(oc)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(oc))) = uP
	Fn = 0
	Pt = *(*float64)(unsafe.Add(a, _consts[67]))
	Fo = *(*int32)(unsafe.Add(a, _consts[68]))
	Fp = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pt)+Fo))) = uint8(Fp)
	Fq = *(*int32)(unsafe.Add(a, _consts[68]))
	oj = Fq + 1
	*(*int32)(unsafe.Add(a, _consts[68])) = oj
	Pu = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(oj)
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e9
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N0
	el = b + 848
	ok = base.I32_trunc_sat_f64_u(Pu)
	Fn3801(m, el, ok, b+592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e9
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N1
	Fn3801(m, el, ok, b+576)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[68]))
	ol = Fr + 4
	hg = *(*int32)(unsafe.Add(a, _consts[69]))
	if ol <= hg {
		goto i3
	}
	if hg != 0 {
		goto i4
	}
	dd = float64(4096)
i5:
	if base.F64_gt(dd, float64(-2.147483649e+09)) == 0 {
		goto bK
	}
	if base.F64_lt(dd, float64(2.147483648e+09)) == 0 {
		goto bK
	}
	om = base.I32_trunc_sat_f64_s(dd)
i6:
	aa = om
i7:
	if aa < ol {
		aa = aa << 1
		goto i7
	}
	if uint32(aa) < 8193 {
		goto i8
	}
	Ft = Fn3718(m, aa, 0)
	a = m.M
	ci = Ft
U:
	oo = 2147483647
	if uint32(ci) < uint32(oo) {
		goto i9
	}
	hi = oo
ja:
	wq = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wq, float64(0)) != 0 {
		goto bL
	}
	FB = 0
	op = *(*int32)(unsafe.Add(a, _consts[68]))
	if op == FB {
		goto bL
	}
	oq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, oq+hi, oq+base.I32_trunc_sat_f64_u(wq), op)
bL:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	FC = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(hi)
	*(*int32)(unsafe.Add(a, _consts[69])) = aa
i3:
	uQ = 0
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = uQ
	*(*int64)(unsafe.Add(a, uint32(el))) = uQ
	FD = 0
	Pv = *(*float64)(unsafe.Add(a, _consts[67]))
	FE = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pv)+FE))) = FD
	FF = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = FF + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pw = *(*float64)(unsafe.Add(a, _consts[71]))
	or = base.I32_trunc_sat_f64_u(Pw)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(or)
	if -1 < ef {
		en = ef
		goto jb
	}
	if base.F64_gt(fo, float64(0)) != 0 {
		goto jc
	}
	os = 0
jd:
	en = os
jb:
	if 2147483646 < uint32(en) {
		goto bM
	}
	if base.F64_ne(fo, base.F64_convert_i32_u(en)) != 0 {
		goto bM
	}
	FG = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FG)
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uR
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N2
	Fn3793(m, or, en, b+512)
	a = m.M
je:
	Px = *(*float64)(unsafe.Add(a, _consts[65]))
	ot = *(*int32)(unsafe.Add(a, uint32(c+ee*24+base.I32_trunc_sat_f64_u(Px))+16))
	if ot != -1 {
		g1 = ot
		g2 = ee
		ee = g1
		nL = g2
		goto iv
	}
	ou = ee
	goto iu
bB:
	if base.F64_lt(bF, float64(0)) != 0 {
		goto jf
	}
	nN = 2147483647
jg:
	if base.F64_ne(bF, bF) != 0 {
		goto jh
	}
	nO = nN
ji:
	ef = nO
	goto iw
jf:
	nN = -2147483648
	goto jg
jh:
	nO = 0
	goto ji
bC:
	Es = Fn3705(m, c9)
	a = m.M
	nR = Es
	goto iA
iy:
	c9 = base.F64_convert_i32_s(g3)
	goto iz
iC:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[74]))))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(nS<<1)+uint32(_consts[5]))))
	g4 = nS * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[6])))
	Eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[7])))
	if uint32(Eu) <= uint32(a7) {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[6]))) = a7 + eg
	Ev = 0
	Ew = *(*int32)(unsafe.Add(a, _consts[8]))
	Ex = 254
	*(*uint8)(unsafe.Add(a, uint32(Ew+int32(uint32(a7)>>4)))) = uint8(Ex)
	if eg == Ev {
		ce = a7
		goto Q
	}
	Ey = 0
	Ez = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Ez+a7, Ey, eg)
	ce = a7
	goto Q
jj:
	EA = Fn3718(m, eg, 0)
	a = m.M
	ce = EA
	goto Q
iD:
	g5 = ce
	goto iE
bE:
	EG = Fn3705(m, da)
	a = m.M
	nY = EG
	goto iI
iG:
	da = base.F64_convert_i32_s(g7)
	goto iH
iK:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[74]))))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(nZ<<1)+uint32(_consts[5]))))
	g8 = nZ * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[6])))
	EI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[7])))
	if uint32(EI) <= uint32(a8) {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[6]))) = a8 + eh
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[8]))
	EL = 254
	*(*uint8)(unsafe.Add(a, uint32(EK+int32(uint32(a8)>>4)))) = uint8(EL)
	if eh == EJ {
		cf = a8
		goto R
	}
	EM = 0
	EN = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, EN+a8, EM, eh)
	cf = a8
	goto R
jk:
	EO = Fn3718(m, eh, 0)
	a = m.M
	cf = EO
	goto R
iL:
	g9 = cf
	goto iM
bG:
	EV = Fn3705(m, db)
	a = m.M
	n7 = EV
	goto iQ
iO:
	db = base.F64_convert_i32_s(ha)
	goto iP
iS:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[74]))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(n8<<1)+uint32(_consts[5]))))
	hb = n8 * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[6])))
	EX = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[7])))
	if uint32(EX) <= uint32(a9) {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[6]))) = a9 + ej
	EY = 0
	EZ = *(*int32)(unsafe.Add(a, _consts[8]))
	E0 = 254
	*(*uint8)(unsafe.Add(a, uint32(EZ+int32(uint32(a9)>>4)))) = uint8(E0)
	if ej == EY {
		cg = a9
		goto S
	}
	E1 = 0
	E2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, E2+a9, E1, ej)
	cg = a9
	goto S
jl:
	E3 = Fn3718(m, ej, 0)
	a = m.M
	cg = E3
	goto S
iT:
	hc = cg
	goto iU
bI:
	Fc = Fn3705(m, dc)
	a = m.M
	oe = Fc
	goto iY
iW:
	dc = base.F64_convert_i32_s(hd)
	goto iX
i0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[74]))))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(of<<1)+uint32(_consts[5]))))
	he = of * 12
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[6])))
	Fe = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[7])))
	if uint32(Fe) <= uint32(ba) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[6]))) = ba + ek
	Ff = 0
	Fg = *(*int32)(unsafe.Add(a, _consts[8]))
	Fh = 254
	*(*uint8)(unsafe.Add(a, uint32(Fg+int32(uint32(ba)>>4)))) = uint8(Fh)
	if ek == Ff {
		ch = ba
		goto T
	}
	Fi = 0
	Fj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Fj+ba, Fi, ek)
	ch = ba
	goto T
jm:
	Fk = Fn3718(m, ek, 0)
	a = m.M
	ch = Fk
	goto T
i1:
	hf = ch
	goto i2
bK:
	Fs = Fn3705(m, dd)
	a = m.M
	om = Fs
	goto i6
i4:
	dd = base.F64_convert_i32_s(hg)
	goto i5
i8:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[74]))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(on<<1)+uint32(_consts[5]))))
	hh = on * 12
	bb = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[6])))
	Fu = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[7])))
	if uint32(Fu) <= uint32(bb) {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[6]))) = bb + em
	Fv = 0
	Fw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fx = 254
	*(*uint8)(unsafe.Add(a, uint32(Fw+int32(uint32(bb)>>4)))) = uint8(Fx)
	if em == Fv {
		ci = bb
		goto U
	}
	Fy = 0
	Fz = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Fz+bb, Fy, em)
	ci = bb
	goto U
jn:
	FA = Fn3718(m, em, 0)
	a = m.M
	ci = FA
	goto U
i9:
	hi = ci
	goto ja
jc:
	os = -1
	goto jd
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = fo
	FH = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(FH)
	fa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fa
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fa
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N6
	Fn1775(m, b+832, b+560, b+544, b+528)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto b
	}
	goto je
dm:
	ow = -1
	goto dn
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fp
	FL = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(FL)
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fb
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fb
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Ob
	Fn1775(m, b+816, b+496, b+480, b+464)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto b
	}
	goto a
dg:
	oz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if oz == -1 {
		goto a
	}
	oA = oz
	hk = -1
jo:
	cj = hk + 1
	oB = *(*int32)(unsafe.Add(a, uint32(c+fr+oA*24)+16))
	if oB != -1 {
		oA = oB
		hk = cj
		goto jo
	}
	oC = 0
	ep = hk + 2
	eq = oC
	hl = cj
	hm = cj
jp:
	PA = *(*float64)(unsafe.Add(a, _consts[65]))
	oD = base.I32_trunc_sat_f64_u(PA)
	hn = *(*int32)(unsafe.Add(a, uint32(aB+oD)+12))
	if uint32(ep) < 2 {
		goto df
	}
	ck = c + oD
	if 4294967292 < uint32(oC-cj+eq) {
		oH = hn
		goto jq
	}
	oE = hn
	oF = hm & -4
jr:
	er = 24
	FO = *(*int32)(unsafe.Add(a, uint32(ck+oE*er)+16))
	FP = *(*int32)(unsafe.Add(a, uint32(ck+FO*er)+16))
	FQ = *(*int32)(unsafe.Add(a, uint32(ck+FP*er)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ck+FQ*er)+16))
	oG = oF + -4
	if oG != 0 {
		oE = ho
		oF = oG
		goto jr
	}
	if (cj-eq)&3 == 0 {
		oM = ho
		goto js
	}
	oH = ho
jq:
	oI = oH
	oJ = hl & 3
jt:
	oK = *(*int32)(unsafe.Add(a, uint32(ck+oI*24)+16))
	oL = oJ + -1
	if oL != 0 {
		oI = oK
		oJ = oL
		goto jt
	}
	oM = oK
js:
	Fn1744(m, b+848, oM, j)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto b
	}
	oN = -1
	oO = 1
	if oO < ep {
		ep = ep + oN
		eq = eq + oO
		hl = hl + 3
		hm = hm + oN
		goto jp
	}
	goto a
cI:
	FU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if FU != 0 {
		goto ju
	}
	oQ = 0
jv:
	ab = oQ
	goto i
cH:
	FT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ab = base.B2i32(FT < 65536)
	goto i
ju:
	oQ = 2
	goto jv
h:
	HO = 0
	PX = *(*float64)(unsafe.Add(a, _consts[71]))
	eD = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	u7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u7
	u8 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u7
	qk = base.I32_trunc_sat_f64_u(PX)
	Fn3801(m, b+848, qk, b+224)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(c+qk)))
	bG = base.F64_add(base.F64_convert_i32_u(HP), float64(-1))
	if base.F64_gt(bG, float64(-2.147483649e+09)) == HO {
		goto bN
	}
	if base.F64_lt(bG, float64(2.147483648e+09)) == 0 {
		goto bN
	}
	l = base.I32_trunc_sat_f64_s(bG)
jw:
	eE = int32(uint32(eD) >> 16)
	if k != 1 {
		goto jx
	}
	if o != 0 {
		goto bO
	}
	HQ = 0
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	PY = *(*float64)(unsafe.Add(a, _consts[65]))
	q = eF + es*24 + base.I32_trunc_sat_f64_u(PY)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch eG + -1 {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2:
		bh = 1
		goto d
	default:
	}
	if eG&251 != 0 {
		goto jA
	}
	r = 0
c:
	if r == 0 {
		goto jB
	}
	qC = b + 848
	HZ = 11
	H0 = 0
	H1 = m.G0
	qD = 16
	hW = H1 - qD
	m.G0 = hW
	qE = 1
	Fn1609(m, hW, qE)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, _consts[1]))
	P2 = *(*float64)(unsafe.Add(a, _consts[67]))
	H3 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(H2+base.I32_trunc_sat_f64_u(P2)+H3))) = uint8(HZ)
	u9 = 0
	*(*int64)(unsafe.Add(a, uint32(qC))) = u9
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = u9
	H4 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = H4 + qE
	m.G0 = hW + qD
	if et == 0 {
		goto jC
	}
	qF = b + 848
	H5 = 0
	H6 = *(*int32)(unsafe.Add(a, _consts[68]))
	H7 = m.G0
	qG = 16
	hX = H7 - qG
	m.G0 = hX
	qH = 4
	Fn1609(m, hX, qH)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[1]))
	P3 = *(*float64)(unsafe.Add(a, _consts[67]))
	H9 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(H8+base.I32_trunc_sat_f64_u(P3)+H9))) = H6 + 8
	va = 0
	*(*int64)(unsafe.Add(a, uint32(qF))) = va
	*(*int64)(unsafe.Add(a, uint32(qF)+8)) = va
	Ia = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Ia + qH
	m.G0 = hX + qG
	qI = b + 848
	Ib = 0
	Ic = m.G0
	qJ = 64
	e = Ic - qJ
	m.G0 = e
	P4 = *(*float64)(unsafe.Add(a, _consts[72]))
	Id = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(Id)
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fd
	Oc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Oc
	hY = e + 48
	qK = base.I32_trunc_sat_f64_u(P4)
	Fn3801(m, hY, qK, e+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fd
	Od = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = Od
	Fn3801(m, hY, qK, e)
	a = m.M
	qL = 4
	Fn1609(m, hY, qL)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[1]))
	P5 = *(*float64)(unsafe.Add(a, _consts[67]))
	If = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(Ie+base.I32_trunc_sat_f64_u(P5)+If))) = Ib
	vb = 0
	*(*int64)(unsafe.Add(a, uint32(qI))) = vb
	*(*int64)(unsafe.Add(a, uint32(qI)+8)) = vb
	Ig = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Ig + qL
	m.G0 = e + qJ
bO:
	if eE != 0 {
		qS = b + 848
		It = 19
		Iu = 0
		Iv = m.G0
		qT = 16
		h2 = Iv - qT
		m.G0 = h2
		qU = 1
		Fn1609(m, h2, qU)
		a = m.M
		Iw = *(*int32)(unsafe.Add(a, _consts[1]))
		P9 = *(*float64)(unsafe.Add(a, _consts[67]))
		Ix = *(*int32)(unsafe.Add(a, _consts[68]))
		*(*uint8)(unsafe.Add(a, uint32(Iw+base.I32_trunc_sat_f64_u(P9)+Ix))) = uint8(It)
		ve = 0
		*(*int64)(unsafe.Add(a, uint32(qS))) = ve
		*(*int64)(unsafe.Add(a, uint32(qS)+8)) = ve
		Iy = *(*int32)(unsafe.Add(a, _consts[68]))
		*(*int32)(unsafe.Add(a, _consts[68])) = Iy + qU
		m.G0 = h2 + qT
		qV = b + 848
		qW = eD & 65535
		Iz = 0
		IA = m.G0
		qX = 16
		h3 = IA - qX
		m.G0 = h3
		qY = 2
		Fn1609(m, h3, qY)
		a = m.M
		vf = 0
		*(*int64)(unsafe.Add(a, uint32(qV))) = vf
		*(*int64)(unsafe.Add(a, uint32(qV)+8)) = vf
		qZ = *(*int32)(unsafe.Add(a, _consts[68]))
		*(*int32)(unsafe.Add(a, _consts[68])) = qZ + qY
		IB = *(*int32)(unsafe.Add(a, _consts[1]))
		Qa = *(*float64)(unsafe.Add(a, _consts[67]))
		*(*uint16)(unsafe.Add(a, uint32(qZ+(IB+base.I32_trunc_sat_f64_u(Qa))))) = uint16(qW)
		m.G0 = h3 + qX
		q0 = b + 848
		IC = qW + eE
		ID = 0
		IE = m.G0
		q1 = 16
		h4 = IE - q1
		m.G0 = h4
		q2 = 2
		Fn1609(m, h4, q2)
		a = m.M
		vg = 0
		*(*int64)(unsafe.Add(a, uint32(q0))) = vg
		*(*int64)(unsafe.Add(a, uint32(q0)+8)) = vg
		q3 = *(*int32)(unsafe.Add(a, _consts[68]))
		*(*int32)(unsafe.Add(a, _consts[68])) = q3 + q2
		IF = *(*int32)(unsafe.Add(a, _consts[1]))
		Qb = *(*float64)(unsafe.Add(a, _consts[67]))
		*(*uint16)(unsafe.Add(a, uint32(q3+(IF+base.I32_trunc_sat_f64_u(Qb))))) = uint16(IC)
		m.G0 = h4 + q1
	}
	Fn1744(m, b+848, es, j)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto b
	}
	Fn2174(m, b+848, l)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto b
	}
	goto a
jD:
	ps = b + 848
	GD = 10
	GE = 0
	GF = m.G0
	pt = 16
	hz = GF - pt
	m.G0 = hz
	pu = 1
	Fn1609(m, hz, pu)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, _consts[1]))
	PM = *(*float64)(unsafe.Add(a, _consts[67]))
	GH = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(GG+base.I32_trunc_sat_f64_u(PM)+GH))) = uint8(GD)
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(ps))) = u1
	*(*int64)(unsafe.Add(a, uint32(ps)+8)) = u1
	GI = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = GI + pu
	m.G0 = hz + pt
	ew = 0
	goto j
cJ:
	ph = 1
	if ab != ph {
		goto jD
	}
	pi = b + 848
	Gk = 7
	Gl = 0
	Gm = m.G0
	pj = 16
	hw = Gm - pj
	m.G0 = hw
	pk = 1
	Fn1609(m, hw, pk)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, _consts[1]))
	PI = *(*float64)(unsafe.Add(a, _consts[67]))
	Go = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(Gn+base.I32_trunc_sat_f64_u(PI)+Go))) = uint8(Gk)
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(pi))) = uY
	*(*int64)(unsafe.Add(a, uint32(pi)+8)) = uY
	Gp = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Gp + pk
	m.G0 = hw + pj
	ew = ph
	goto j
bP:
	if ev == -1 {
		goto e
	}
	if 65535 < ev {
		goto e
	}
	oW = b + 848
	F0 = 32
	F1 = 0
	F2 = m.G0
	oX = 16
	hr = F2 - oX
	m.G0 = hr
	oY = 1
	Fn1609(m, hr, oY)
	a = m.M
	F3 = *(*int32)(unsafe.Add(a, _consts[1]))
	PD = *(*float64)(unsafe.Add(a, _consts[67]))
	F4 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(F3+base.I32_trunc_sat_f64_u(PD)+F4))) = uint8(F0)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(oW))) = uT
	*(*int64)(unsafe.Add(a, uint32(oW)+8)) = uT
	F5 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = F5 + oY
	m.G0 = hr + oX
	oZ = b + 848
	F6 = 0
	F7 = m.G0
	o0 = 16
	hs = F7 - o0
	m.G0 = hs
	o1 = 1
	Fn1609(m, hs, o1)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, _consts[1]))
	PE = *(*float64)(unsafe.Add(a, _consts[67]))
	F9 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(F8+base.I32_trunc_sat_f64_u(PE)+F9))) = uint8(j)
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(oZ))) = uU
	*(*int64)(unsafe.Add(a, uint32(oZ)+8)) = uU
	Ga = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Ga + o1
	m.G0 = hs + o0
	o2 = b + 848
	Gb = 0
	Gc = m.G0
	o3 = 16
	ht = Gc - o3
	m.G0 = ht
	o4 = 2
	Fn1609(m, ht, o4)
	a = m.M
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(o2))) = uV
	*(*int64)(unsafe.Add(a, uint32(o2)+8)) = uV
	o5 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = o5 + o4
	Gd = *(*int32)(unsafe.Add(a, _consts[1]))
	PF = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(o5+(Gd+base.I32_trunc_sat_f64_u(PF))))) = uint16(o)
	m.G0 = ht + o3
	if k == -1 {
		goto jE
	}
	ay = base.F64_convert_i32_s(k)
jF:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto bQ
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto bQ
	}
	o8 = base.I32_trunc_sat_f64_s(ay)
jG:
	o9 = b + 848
	Ge = 0
	Gf = m.G0
	pa = 16
	hu = Gf - pa
	m.G0 = hu
	pb = 2
	Fn1609(m, hu, pb)
	a = m.M
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(o9))) = uW
	*(*int64)(unsafe.Add(a, uint32(o9)+8)) = uW
	pc = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = pc + pb
	Gg = *(*int32)(unsafe.Add(a, _consts[1]))
	PG = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(pc+(Gg+base.I32_trunc_sat_f64_u(PG))))) = uint16(o8)
	m.G0 = hu + pa
	pd = b + 848
	Gh = 0
	Gi = m.G0
	pe = 16
	hv = Gi - pe
	m.G0 = hv
	pf = 2
	Fn1609(m, hv, pf)
	a = m.M
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(pd))) = uX
	*(*int64)(unsafe.Add(a, uint32(pd)+8)) = uX
	pg = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = pg + pf
	Gj = *(*int32)(unsafe.Add(a, _consts[1]))
	PH = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(pg+(Gj+base.I32_trunc_sat_f64_u(PH))))) = uint16(ev)
	m.G0 = hv + pe
	goto a
cK:
	PC = *(*float64)(unsafe.Add(a, _consts[66]))
	oU = c + base.I32_trunc_sat_f64_u(PC) + hq<<3
	FY = *(*int32)(unsafe.Add(a, uint32(oU)))
	if FY != 1 {
		goto e
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if FZ < 1114111 {
		goto jH
	}
	oV = 0
jI:
	ev = oV
	goto bP
cL:
	PB = *(*float64)(unsafe.Add(a, _consts[66]))
	eu = c + base.I32_trunc_sat_f64_u(PB) + hq<<3
	FV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if FV != 0 {
		goto e
	}
	FW = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	if FW < 1114111 {
		goto e
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	FX = *(*int32)(unsafe.Add(a, uint32(eu+8)))
	if FX-oS == 2 {
		goto jJ
	}
	oT = -1
jK:
	ev = oT
	goto bP
jJ:
	oT = oS + 1
	goto jK
jH:
	oV = -1
	goto jI
bQ:
	if base.F64_lt(ay, float64(0)) != 0 {
		goto jL
	}
	o6 = 2147483647
jM:
	if base.F64_ne(ay, ay) != 0 {
		goto jN
	}
	o7 = o6
jO:
	o8 = o7
	goto jG
jE:
	ay = float64(65535)
	goto jF
jL:
	o6 = -2147483648
	goto jM
jN:
	o7 = 0
	goto jO
cM:
	pp = b + 848
	Gx = 9
	Gy = 0
	Gz = m.G0
	pq = 16
	hy = Gz - pq
	m.G0 = hy
	pr = 1
	Fn1609(m, hy, pr)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, _consts[1]))
	PL = *(*float64)(unsafe.Add(a, _consts[67]))
	GB = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(GA+base.I32_trunc_sat_f64_u(PL)+GB))) = uint8(Gx)
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(pp))) = u0
	*(*int64)(unsafe.Add(a, uint32(pp)+8)) = u0
	GC = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = GC + pr
	m.G0 = hy + pq
	ew = pl
	goto j
ao:
	GL = Fn3705(m, de)
	a = m.M
	px = GL
	goto cQ
cO:
	de = base.F64_convert_i32_s(hA)
	goto cP
cS:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[74]))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(py<<1)+uint32(_consts[5]))))
	hB = py * 12
	bd = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[6])))
	GN = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[7])))
	if uint32(GN) <= uint32(bd) {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[6]))) = bd + ex
	GO = 0
	GP = *(*int32)(unsafe.Add(a, _consts[8]))
	GQ = 254
	*(*uint8)(unsafe.Add(a, uint32(GP+int32(uint32(bd)>>4)))) = uint8(GQ)
	if ex == GO {
		cl = bd
		goto k
	}
	GR = 0
	GS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, GS+bd, GR, ex)
	cl = bd
	goto k
jP:
	GT = Fn3718(m, ex, 0)
	a = m.M
	cl = GT
	goto k
cT:
	hC = cl
	goto cU
aq:
	GY = Fn3705(m, df)
	a = m.M
	pF = GY
	goto cY
cW:
	df = base.F64_convert_i32_s(hD)
	goto cX
c0:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[74]))))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(pG<<1)+uint32(_consts[5]))))
	hE = pG * 12
	be = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[6])))
	G1 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[7])))
	if uint32(G1) <= uint32(be) {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[6]))) = be + ey
	G2 = 0
	G3 = *(*int32)(unsafe.Add(a, _consts[8]))
	G4 = 254
	*(*uint8)(unsafe.Add(a, uint32(G3+int32(uint32(be)>>4)))) = uint8(G4)
	if ey == G2 {
		cm = be
		goto l
	}
	G5 = 0
	G6 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, G6+be, G5, ey)
	cm = be
	goto l
jQ:
	G7 = Fn3718(m, ey, 0)
	a = m.M
	cm = G7
	goto l
c1:
	hF = cm
	goto c2
as:
	if base.F64_lt(az, float64(0)) != 0 {
		goto jR
	}
	pL = 2147483647
jS:
	if base.F64_ne(az, az) != 0 {
		goto jT
	}
	pM = pL
jU:
	pN = pM
	goto c5
c3:
	az = float64(65535)
	goto c4
jR:
	pL = -2147483648
	goto jS
jT:
	pM = 0
	goto jU
at:
	Hd = Fn3705(m, dg)
	a = m.M
	pQ = Hd
	goto c9
c7:
	dg = base.F64_convert_i32_s(hG)
	goto c8
db:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[74]))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(pR<<1)+uint32(_consts[5]))))
	hH = pR * 12
	bf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[6])))
	Hf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[7])))
	if uint32(Hf) <= uint32(bf) {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[6]))) = bf + ez
	Hg = 0
	Hh = *(*int32)(unsafe.Add(a, _consts[8]))
	Hi = 254
	*(*uint8)(unsafe.Add(a, uint32(Hh+int32(uint32(bf)>>4)))) = uint8(Hi)
	if ez == Hg {
		cn = bf
		goto m
	}
	Hj = 0
	Hk = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Hk+bf, Hj, ez)
	cn = bf
	goto m
jV:
	Hl = Fn3718(m, ez, 0)
	a = m.M
	cn = Hl
	goto m
dc:
	hI = cn
	goto dd
de:
	if ab != 2 {
		goto a
	}
	Ht = 0
	PS = *(*float64)(unsafe.Add(a, _consts[66]))
	PT = *(*float64)(unsafe.Add(a, _consts[65]))
	p0 = hp + base.I32_trunc_sat_f64_u(PT)
	hL = *(*int32)(unsafe.Add(a, uint32(p0)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	p1 = hL + hM
	Hu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PS)+p1<<3+-4)))
	if 255 < Hu {
		goto jW
	}
	p2 = b + 848
	Hv = 0
	Hw = *(*int32)(unsafe.Add(a, _consts[68]))
	p3 = Hw + 32
	hN = *(*int32)(unsafe.Add(a, _consts[69]))
	if p3 <= hN {
		goto jX
	}
	if hN != 0 {
		goto jY
	}
	dh = float64(4096)
jZ:
	if base.F64_gt(dh, float64(-2.147483649e+09)) == 0 {
		goto bR
	}
	if base.F64_lt(dh, float64(2.147483648e+09)) == 0 {
		goto bR
	}
	p4 = base.I32_trunc_sat_f64_s(dh)
j0:
	af = p4
j1:
	if af < p3 {
		af = af << 1
		goto j1
	}
	if uint32(af) < 8193 {
		goto j2
	}
	Hy = Fn3718(m, af, 0)
	a = m.M
	co = Hy
V:
	p6 = 2147483647
	if uint32(co) < uint32(p6) {
		goto j3
	}
	hP = p6
j4:
	wu = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wu, float64(0)) != 0 {
		goto bS
	}
	HG = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[68]))
	if p7 == HG {
		goto bS
	}
	p8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, p8+hP, p8+base.I32_trunc_sat_f64_u(wu), p7)
bS:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	HH = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(hP)
	*(*int32)(unsafe.Add(a, _consts[69])) = af
jX:
	u6 = 0
	*(*int64)(unsafe.Add(a, uint32(p2)+8)) = u6
	*(*int64)(unsafe.Add(a, uint32(p2))) = u6
	HI = 0
	PU = *(*float64)(unsafe.Add(a, _consts[67]))
	eB = c + base.I32_trunc_sat_f64_u(PU) + hJ
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(eB)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB))) = fc
	HJ = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = HJ + 32
	if hL < 1 {
		goto a
	}
	PV = *(*float64)(unsafe.Add(a, _consts[66]))
	eC = hM
	jb = PV
j5:
	p9 = base.I32_trunc_sat_f64_u(jb)
	qa = eC << 3
	qb = *(*int32)(unsafe.Add(a, uint32(c+p9+qa)))
	qc = c + qa
	HK = *(*int32)(unsafe.Add(a, uint32(qc+p9)+4))
	if HK < qb {
		ww = jb
		goto j6
	}
	cp = qb
j7:
	PW = *(*float64)(unsafe.Add(a, _consts[67]))
	qd = cp>>3 + hJ + base.I32_trunc_sat_f64_u(PW)
	qe = 2147483647
	if uint32(qd) < uint32(qe) {
		goto j8
	}
	qf = qe
j9:
	qg = c + qf
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	qh = 1
	HM = int32(int64(HL) | int64(qh<<(uint(cp&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(qg))) = uint8(HM)
	qi = cp + qh
	if qi < cp {
		goto ka
	}
	hQ = qi
kb:
	wv = *(*float64)(unsafe.Add(a, _consts[66]))
	HN = *(*int32)(unsafe.Add(a, uint32(qc+base.I32_trunc_sat_f64_u(wv))+4))
	if hQ <= HN {
		cp = hQ
		goto j7
	}
	ww = wv
j6:
	qj = eC + 1
	if qj < eC {
		goto kc
	}
	hR = qj
kd:
	if hR < p1 {
		eC = hR
		jb = ww
		goto j5
	}
	goto a
jW:
	Fn1743(m, b+848, hM, hL)
	a = m.M
	goto a
bR:
	Hx = Fn3705(m, dh)
	a = m.M
	p4 = Hx
	goto j0
jY:
	dh = base.F64_convert_i32_s(hN)
	goto jZ
j2:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[74]))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(p5<<1)+uint32(_consts[5]))))
	hO = p5 * 12
	bg = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[6])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[7])))
	if uint32(Hz) <= uint32(bg) {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[6]))) = bg + eA
	HA = 0
	HB = *(*int32)(unsafe.Add(a, _consts[8]))
	HC = 254
	*(*uint8)(unsafe.Add(a, uint32(HB+int32(uint32(bg)>>4)))) = uint8(HC)
	if eA == HA {
		co = bg
		goto V
	}
	HD = 0
	HE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, HE+bg, HD, eA)
	co = bg
	goto V
ke:
	HF = Fn3718(m, eA, 0)
	a = m.M
	co = HF
	goto V
j3:
	hP = co
	goto j4
j8:
	qf = qd
	goto j9
ka:
	hQ = 2147483647
	goto kb
kc:
	hR = 2147483647
	goto kd
bN:
	if base.F64_lt(bG, float64(0)) != 0 {
		goto kf
	}
	ql = 2147483647
kg:
	if base.F64_ne(bG, bG) != 0 {
		goto kh
	}
	qm = ql
ki:
	l = qm
	goto jw
kf:
	ql = -2147483648
	goto kg
kh:
	qm = 0
	goto ki
W:
	IK = 0
	Qc = *(*float64)(unsafe.Add(a, _consts[71]))
	vh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vh
	vi = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vh
	q4 = base.I32_trunc_sat_f64_u(Qc)
	Fn3801(m, b+848, q4, b+208)
	a = m.M
	IL = *(*int32)(unsafe.Add(a, uint32(c+q4)))
	bH = base.F64_add(base.F64_convert_i32_u(IL), float64(-1))
	if base.F64_gt(bH, float64(-2.147483649e+09)) == IK {
		goto bT
	}
	if base.F64_lt(bH, float64(2.147483648e+09)) == 0 {
		goto bT
	}
	ag = base.I32_trunc_sat_f64_s(bH)
kj:
	if base.F64_eq(fq, float64(0)) != 0 {
		goto kk
	}
	q7 = b + 848
	IM = 0
	IN = *(*int32)(unsafe.Add(a, _consts[68]))
	q8 = IN + 1
	h6 = *(*int32)(unsafe.Add(a, _consts[69]))
	if q8 <= h6 {
		goto kl
	}
	if h6 != 0 {
		goto km
	}
	dk = float64(4096)
kn:
	if base.F64_gt(dk, float64(-2.147483649e+09)) == 0 {
		goto bU
	}
	if base.F64_lt(dk, float64(2.147483648e+09)) == 0 {
		goto bU
	}
	q9 = base.I32_trunc_sat_f64_s(dk)
ko:
	ah = q9
kp:
	if ah < q8 {
		ah = ah << 1
		goto kp
	}
	if uint32(ah) < 8193 {
		goto kq
	}
	IP = Fn3718(m, ah, 0)
	a = m.M
	cq = IP
X:
	rb = 2147483647
	if uint32(cq) < uint32(rb) {
		goto kr
	}
	h8 = rb
ks:
	wy = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wy, float64(0)) != 0 {
		goto bV
	}
	IX = 0
	rc = *(*int32)(unsafe.Add(a, _consts[68]))
	if rc == IX {
		goto bV
	}
	rd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, rd+h8, rd+base.I32_trunc_sat_f64_u(wy), rc)
bV:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	IY = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(h8)
	*(*int32)(unsafe.Add(a, _consts[69])) = ah
kl:
	vj = 0
	*(*int64)(unsafe.Add(a, uint32(q7)+8)) = vj
	*(*int64)(unsafe.Add(a, uint32(q7))) = vj
	IZ = 0
	Qd = *(*float64)(unsafe.Add(a, _consts[67]))
	I0 = *(*int32)(unsafe.Add(a, _consts[68]))
	I1 = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qd)+I0))) = uint8(I1)
	re = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = re + 1
	rf = b + 848
	rg = re + 3
	h9 = *(*int32)(unsafe.Add(a, _consts[69]))
	if rg <= h9 {
		goto kt
	}
	if h9 != 0 {
		goto ku
	}
	dl = float64(4096)
kv:
	if base.F64_gt(dl, float64(-2.147483649e+09)) == 0 {
		goto bW
	}
	if base.F64_lt(dl, float64(2.147483648e+09)) == 0 {
		goto bW
	}
	rh = base.I32_trunc_sat_f64_s(dl)
kw:
	ai = rh
kx:
	if ai < rg {
		ai = ai << 1
		goto kx
	}
	if uint32(ai) < 8193 {
		goto ky
	}
	I3 = Fn3718(m, ai, 0)
	a = m.M
	cr = I3
Y:
	rj = 2147483647
	if uint32(cr) < uint32(rj) {
		goto kz
	}
	ib = rj
kA:
	wz = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wz, float64(0)) != 0 {
		goto bX
	}
	Jb = 0
	rk = *(*int32)(unsafe.Add(a, _consts[68]))
	if rk == Jb {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, rl+ib, rl+base.I32_trunc_sat_f64_u(wz), rk)
bX:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Jc = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(ib)
	*(*int32)(unsafe.Add(a, _consts[69])) = ai
kt:
	vk = 0
	*(*int64)(unsafe.Add(a, uint32(rf)+8)) = vk
	*(*int64)(unsafe.Add(a, uint32(rf))) = vk
	Jd = 0
	rm = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = rm + 2
	Qe = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(rm+(c+base.I32_trunc_sat_f64_u(Qe))))) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Qf = *(*float64)(unsafe.Add(a, _consts[71]))
	rn = base.I32_trunc_sat_f64_u(Qf)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(rn)
	jd = base.F64_convert_i32_s(ag)
	if -1 < ag {
		eL = ag
		goto kB
	}
	if base.F64_gt(jd, float64(0)) != 0 {
		goto kC
	}
	ro = 0
kD:
	eL = ro
kB:
	if 2147483646 < uint32(eL) {
		goto bY
	}
	if base.F64_ne(jd, base.F64_convert_i32_u(eL)) != 0 {
		goto bY
	}
	Je = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Je)
	vl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vl
	Og = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Og
	Fn3793(m, rn, eL, b+144)
	a = m.M
kE:
	rp = b + 848
	Jh = 0
	Ji = *(*int32)(unsafe.Add(a, _consts[68]))
	rq = Ji + 1
	ic = *(*int32)(unsafe.Add(a, _consts[69]))
	if rq <= ic {
		goto kF
	}
	if ic != 0 {
		goto kG
	}
	dm = float64(4096)
kH:
	if base.F64_gt(dm, float64(-2.147483649e+09)) == 0 {
		goto bZ
	}
	if base.F64_lt(dm, float64(2.147483648e+09)) == 0 {
		goto bZ
	}
	rr = base.I32_trunc_sat_f64_s(dm)
kI:
	aj = rr
kJ:
	if aj < rq {
		aj = aj << 1
		goto kJ
	}
	if uint32(aj) < 8193 {
		goto kK
	}
	Jk = Fn3718(m, aj, 0)
	a = m.M
	cs = Jk
Z:
	rt = 2147483647
	if uint32(cs) < uint32(rt) {
		goto kL
	}
	ie = rt
kM:
	wA = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wA, float64(0)) != 0 {
		goto b0
	}
	Js = 0
	ru = *(*int32)(unsafe.Add(a, _consts[68]))
	if ru == Js {
		goto b0
	}
	rv = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, rv+ie, rv+base.I32_trunc_sat_f64_u(wA), ru)
b0:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Jt = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(ie)
	*(*int32)(unsafe.Add(a, _consts[69])) = aj
kF:
	vm = 0
	*(*int64)(unsafe.Add(a, uint32(rp)+8)) = vm
	*(*int64)(unsafe.Add(a, uint32(rp))) = vm
	Ju = 0
	Qg = *(*float64)(unsafe.Add(a, _consts[67]))
	Jv = *(*int32)(unsafe.Add(a, _consts[68]))
	Jw = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qg)+Jv))) = uint8(Jw)
	rw = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = rw + 1
	rx = b + 848
	ry = rw + 3
	ig = *(*int32)(unsafe.Add(a, _consts[69]))
	if ry <= ig {
		goto kN
	}
	if ig != 0 {
		goto kO
	}
	dn = float64(4096)
kP:
	if base.F64_gt(dn, float64(-2.147483649e+09)) == 0 {
		goto b1
	}
	if base.F64_lt(dn, float64(2.147483648e+09)) == 0 {
		goto b1
	}
	rz = base.I32_trunc_sat_f64_s(dn)
kQ:
	ak = rz
kR:
	if ak < ry {
		ak = ak << 1
		goto kR
	}
	if uint32(ak) < 8193 {
		goto kS
	}
	Jy = Fn3718(m, ak, 0)
	a = m.M
	ct = Jy
aa:
	rB = 2147483647
	if uint32(ct) < uint32(rB) {
		goto kT
	}
	ii = rB
kU:
	wB = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wB, float64(0)) != 0 {
		goto b2
	}
	JG = 0
	rC = *(*int32)(unsafe.Add(a, _consts[68]))
	if rC == JG {
		goto b2
	}
	rD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, rD+ii, rD+base.I32_trunc_sat_f64_u(wB), rC)
b2:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	JH = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(ii)
	*(*int32)(unsafe.Add(a, _consts[69])) = ak
kN:
	vn = 0
	*(*int64)(unsafe.Add(a, uint32(rx)+8)) = vn
	*(*int64)(unsafe.Add(a, uint32(rx))) = vn
	JI = 0
	rE = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = rE + 2
	Qh = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(rE+(c+base.I32_trunc_sat_f64_u(Qh))))) = uint16(p)
	rF = b + 848
	JJ = *(*int32)(unsafe.Add(a, _consts[68]))
	rG = JJ + 1
	ij = *(*int32)(unsafe.Add(a, _consts[69]))
	if rG <= ij {
		goto kV
	}
	if ij != 0 {
		goto kW
	}
	do = float64(4096)
kX:
	if base.F64_gt(do, float64(-2.147483649e+09)) == 0 {
		goto b3
	}
	if base.F64_lt(do, float64(2.147483648e+09)) == 0 {
		goto b3
	}
	rH = base.I32_trunc_sat_f64_s(do)
kY:
	al = rH
kZ:
	if al < rG {
		al = al << 1
		goto kZ
	}
	if uint32(al) < 8193 {
		goto k0
	}
	JL = Fn3718(m, al, 0)
	a = m.M
	cu = JL
ab:
	rJ = 2147483647
	if uint32(cu) < uint32(rJ) {
		goto k1
	}
	il = rJ
k2:
	wC = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wC, float64(0)) != 0 {
		goto b4
	}
	JT = 0
	rK = *(*int32)(unsafe.Add(a, _consts[68]))
	if rK == JT {
		goto b4
	}
	rL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, rL+il, rL+base.I32_trunc_sat_f64_u(wC), rK)
b4:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	JU = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(il)
	*(*int32)(unsafe.Add(a, _consts[69])) = al
kV:
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(rF)+8)) = vo
	*(*int64)(unsafe.Add(a, uint32(rF))) = vo
	JV = 0
	Qi = *(*float64)(unsafe.Add(a, _consts[67]))
	JW = *(*int32)(unsafe.Add(a, _consts[68]))
	rM = 1
	JX = et ^ rM
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qi)+JW))) = uint8(JX)
	rN = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = rN + rM
	rO = b + 848
	rP = rN + 3
	im = *(*int32)(unsafe.Add(a, _consts[69]))
	if rP <= im {
		goto k3
	}
	if im != 0 {
		goto k4
	}
	dp = float64(4096)
k5:
	if base.F64_gt(dp, float64(-2.147483649e+09)) == 0 {
		goto b5
	}
	if base.F64_lt(dp, float64(2.147483648e+09)) == 0 {
		goto b5
	}
	rQ = base.I32_trunc_sat_f64_s(dp)
k6:
	am = rQ
k7:
	if am < rP {
		am = am << 1
		goto k7
	}
	if uint32(am) < 8193 {
		goto k8
	}
	JZ = Fn3718(m, am, 0)
	a = m.M
	cv = JZ
ac:
	rS = 2147483647
	if uint32(cv) < uint32(rS) {
		goto k9
	}
	io = rS
la:
	wD = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wD, float64(0)) != 0 {
		goto b6
	}
	J7 = 0
	rT = *(*int32)(unsafe.Add(a, _consts[68]))
	if rT == J7 {
		goto b6
	}
	rU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, rU+io, rU+base.I32_trunc_sat_f64_u(wD), rT)
b6:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	J8 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(io)
	*(*int32)(unsafe.Add(a, _consts[69])) = am
k3:
	vp = 0
	*(*int64)(unsafe.Add(a, uint32(rO)+8)) = vp
	*(*int64)(unsafe.Add(a, uint32(rO))) = vp
	J9 = 0
	rV = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = rV + 2
	Qj = *(*float64)(unsafe.Add(a, _consts[67]))
	rW = 65534
	if o < rW {
		goto lb
	}
	rX = rW
lc:
	*(*uint16)(unsafe.Add(a, uint32(rV+(c+base.I32_trunc_sat_f64_u(Qj))))) = uint16(rX)
	wE = float64(65535)
	if 65534 < k {
		goto ld
	}
	wF = base.F64_convert_i32_s(k)
le:
	if k == -1 {
		goto lf
	}
	aA = wF
lg:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto b7
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto b7
	}
	r0 = base.I32_trunc_sat_f64_s(aA)
lh:
	r1 = b + 848
	Ka = 0
	Kb = *(*int32)(unsafe.Add(a, _consts[68]))
	r2 = Kb + 2
	ip = *(*int32)(unsafe.Add(a, _consts[69]))
	if r2 <= ip {
		goto li
	}
	if ip != 0 {
		goto lj
	}
	dq = float64(4096)
lk:
	if base.F64_gt(dq, float64(-2.147483649e+09)) == 0 {
		goto b8
	}
	if base.F64_lt(dq, float64(2.147483648e+09)) == 0 {
		goto b8
	}
	r3 = base.I32_trunc_sat_f64_s(dq)
ll:
	an = r3
lm:
	if an < r2 {
		an = an << 1
		goto lm
	}
	if uint32(an) < 8193 {
		goto ln
	}
	Kd = Fn3718(m, an, 0)
	a = m.M
	cw = Kd
ad:
	r5 = 2147483647
	if uint32(cw) < uint32(r5) {
		goto lo
	}
	ir = r5
lp:
	wG = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wG, float64(0)) != 0 {
		goto b9
	}
	Kl = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[68]))
	if r6 == Kl {
		goto b9
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, r7+ir, r7+base.I32_trunc_sat_f64_u(wG), r6)
b9:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Km = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(ir)
	*(*int32)(unsafe.Add(a, _consts[69])) = an
li:
	vq = 0
	*(*int64)(unsafe.Add(a, uint32(r1)+8)) = vq
	*(*int64)(unsafe.Add(a, uint32(r1))) = vq
	Kn = 0
	Qk = *(*float64)(unsafe.Add(a, _consts[67]))
	r8 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qk)+r8))) = uint16(r0)
	r9 = r8 + 2
	*(*int32)(unsafe.Add(a, _consts[68])) = r9
	Ql = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(r9)
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ol
	eR = b + 848
	sa = base.I32_trunc_sat_f64_u(Ql)
	Fn3801(m, eR, sa, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	Om = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Om
	Fn3801(m, eR, sa, b+112)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, _consts[68]))
	sb = Ko + 4
	is = *(*int32)(unsafe.Add(a, _consts[69]))
	if sb <= is {
		goto lq
	}
	if is != 0 {
		goto lr
	}
	dr = float64(4096)
ls:
	if base.F64_gt(dr, float64(-2.147483649e+09)) == 0 {
		goto ca
	}
	if base.F64_lt(dr, float64(2.147483648e+09)) == 0 {
		goto ca
	}
	sc = base.I32_trunc_sat_f64_s(dr)
lt:
	ao = sc
lu:
	if ao < sb {
		ao = ao << 1
		goto lu
	}
	if uint32(ao) < 8193 {
		goto lv
	}
	Kq = Fn3718(m, ao, 0)
	a = m.M
	cx = Kq
ae:
	se = 2147483647
	if uint32(cx) < uint32(se) {
		goto lw
	}
	iu = se
lx:
	wH = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wH, float64(0)) != 0 {
		goto cb
	}
	Ky = 0
	sf = *(*int32)(unsafe.Add(a, _consts[68]))
	if sf == Ky {
		goto cb
	}
	sg = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, sg+iu, sg+base.I32_trunc_sat_f64_u(wH), sf)
cb:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Kz = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iu)
	*(*int32)(unsafe.Add(a, _consts[69])) = ao
lq:
	vr = 0
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = vr
	*(*int64)(unsafe.Add(a, uint32(eR))) = vr
	KA = 0
	Qm = *(*float64)(unsafe.Add(a, _consts[67]))
	KB = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qm)+KB))) = KA
	KC = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = KC + 4
cc:
	if eE == 0 {
		goto ly
	}
	sG = b + 848
	Le = 0
	Lf = *(*int32)(unsafe.Add(a, _consts[68]))
	sH = Lf + 1
	iC = *(*int32)(unsafe.Add(a, _consts[69]))
	if sH <= iC {
		goto lz
	}
	if iC != 0 {
		goto lA
	}
	ds = float64(4096)
lB:
	if base.F64_gt(ds, float64(-2.147483649e+09)) == 0 {
		goto cd
	}
	if base.F64_lt(ds, float64(2.147483648e+09)) == 0 {
		goto cd
	}
	sI = base.I32_trunc_sat_f64_s(ds)
lC:
	ap = sI
lD:
	if ap < sH {
		ap = ap << 1
		goto lD
	}
	if uint32(ap) < 8193 {
		goto lE
	}
	Lh = Fn3718(m, ap, 0)
	a = m.M
	cy = Lh
af:
	sK = 2147483647
	if uint32(cy) < uint32(sK) {
		goto lF
	}
	iE = sK
lG:
	wI = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wI, float64(0)) != 0 {
		goto ce
	}
	Lp = 0
	sL = *(*int32)(unsafe.Add(a, _consts[68]))
	if sL == Lp {
		goto ce
	}
	sM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, sM+iE, sM+base.I32_trunc_sat_f64_u(wI), sL)
ce:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Lq = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iE)
	*(*int32)(unsafe.Add(a, _consts[69])) = ap
lz:
	vz = 0
	*(*int64)(unsafe.Add(a, uint32(sG)+8)) = vz
	*(*int64)(unsafe.Add(a, uint32(sG))) = vz
	Lr = 0
	Qw = *(*float64)(unsafe.Add(a, _consts[67]))
	Ls = *(*int32)(unsafe.Add(a, _consts[68]))
	Lt = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qw)+Ls))) = uint8(Lt)
	sN = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = sN + 1
	sO = b + 848
	sP = sN + 3
	iF = *(*int32)(unsafe.Add(a, _consts[69]))
	if sP <= iF {
		goto lH
	}
	if iF != 0 {
		goto lI
	}
	dt = float64(4096)
lJ:
	if base.F64_gt(dt, float64(-2.147483649e+09)) == 0 {
		goto cf
	}
	if base.F64_lt(dt, float64(2.147483648e+09)) == 0 {
		goto cf
	}
	sQ = base.I32_trunc_sat_f64_s(dt)
lK:
	aq = sQ
lL:
	if aq < sP {
		aq = aq << 1
		goto lL
	}
	if uint32(aq) < 8193 {
		goto lM
	}
	Lv = Fn3718(m, aq, 0)
	a = m.M
	cz = Lv
ag:
	sS = 2147483647
	if uint32(cz) < uint32(sS) {
		goto lN
	}
	iH = sS
lO:
	wJ = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wJ, float64(0)) != 0 {
		goto cg
	}
	LD = 0
	sT = *(*int32)(unsafe.Add(a, _consts[68]))
	if sT == LD {
		goto cg
	}
	sU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, sU+iH, sU+base.I32_trunc_sat_f64_u(wJ), sT)
cg:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	LE = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iH)
	*(*int32)(unsafe.Add(a, _consts[69])) = aq
lH:
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(sO)+8)) = vA
	*(*int64)(unsafe.Add(a, uint32(sO))) = vA
	LF = 0
	sV = *(*int32)(unsafe.Add(a, _consts[68]))
	sW = 2
	*(*int32)(unsafe.Add(a, _consts[68])) = sV + sW
	Qx = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(sV+(c+base.I32_trunc_sat_f64_u(Qx))))) = uint16(eD)
	sX = b + 848
	LG = *(*int32)(unsafe.Add(a, _consts[68]))
	sY = LG + sW
	iI = *(*int32)(unsafe.Add(a, _consts[69]))
	if sY <= iI {
		goto lP
	}
	if iI != 0 {
		goto lQ
	}
	du = float64(4096)
lR:
	if base.F64_gt(du, float64(-2.147483649e+09)) == 0 {
		goto ch
	}
	if base.F64_lt(du, float64(2.147483648e+09)) == 0 {
		goto ch
	}
	sZ = base.I32_trunc_sat_f64_s(du)
lS:
	ar = sZ
lT:
	if ar < sY {
		ar = ar << 1
		goto lT
	}
	if uint32(ar) < 8193 {
		goto lU
	}
	LI = Fn3718(m, ar, 0)
	a = m.M
	cA = LI
ah:
	s1 = 2147483647
	if uint32(cA) < uint32(s1) {
		goto lV
	}
	iK = s1
lW:
	wK = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wK, float64(0)) != 0 {
		goto ci
	}
	LQ = 0
	s2 = *(*int32)(unsafe.Add(a, _consts[68]))
	if s2 == LQ {
		goto ci
	}
	s3 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, s3+iK, s3+base.I32_trunc_sat_f64_u(wK), s2)
ci:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	LR = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iK)
	*(*int32)(unsafe.Add(a, _consts[69])) = ar
lP:
	vB = 0
	*(*int64)(unsafe.Add(a, uint32(sX)+8)) = vB
	*(*int64)(unsafe.Add(a, uint32(sX))) = vB
	LS = 0
	s4 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = s4 + 2
	Qy = *(*float64)(unsafe.Add(a, _consts[67]))
	LT = eE + eD
	*(*uint16)(unsafe.Add(a, uint32(s4+(c+base.I32_trunc_sat_f64_u(Qy))))) = uint16(LT)
ly:
	Fn1744(m, b+848, es, j)
	a = m.M
	LU = m.ExcPending
	if LU != 0 {
		goto b
	}
	if base.F64_eq(fq, float64(0)) != 0 {
		goto lX
	}
	s5 = b + 848
	LV = 0
	LW = *(*int32)(unsafe.Add(a, _consts[68]))
	s6 = LW + 1
	iL = *(*int32)(unsafe.Add(a, _consts[69]))
	if s6 <= iL {
		goto lY
	}
	if iL != 0 {
		goto lZ
	}
	dv = float64(4096)
l0:
	if base.F64_gt(dv, float64(-2.147483649e+09)) == 0 {
		goto cj
	}
	if base.F64_lt(dv, float64(2.147483648e+09)) == 0 {
		goto cj
	}
	s7 = base.I32_trunc_sat_f64_s(dv)
l1:
	as = s7
l2:
	if as < s6 {
		as = as << 1
		goto l2
	}
	if uint32(as) < 8193 {
		goto l3
	}
	LY = Fn3718(m, as, 0)
	a = m.M
	cB = LY
ai:
	s9 = 2147483647
	if uint32(cB) < uint32(s9) {
		goto l4
	}
	iN = s9
l5:
	wL = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wL, float64(0)) != 0 {
		goto ck
	}
	Me = 0
	ta = *(*int32)(unsafe.Add(a, _consts[68]))
	if ta == Me {
		goto ck
	}
	tb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, tb+iN, tb+base.I32_trunc_sat_f64_u(wL), ta)
ck:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Mf = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iN)
	*(*int32)(unsafe.Add(a, _consts[69])) = as
lY:
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(s5)+8)) = vC
	*(*int64)(unsafe.Add(a, uint32(s5))) = vC
	Mg = 0
	Qz = *(*float64)(unsafe.Add(a, _consts[67]))
	Mh = *(*int32)(unsafe.Add(a, _consts[68]))
	Mi = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qz)+Mh))) = uint8(Mi)
	tc = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = tc + 1
	td = b + 848
	te = tc + 3
	iO = *(*int32)(unsafe.Add(a, _consts[69]))
	if te <= iO {
		goto l6
	}
	if iO != 0 {
		goto l7
	}
	dw = float64(4096)
l8:
	if base.F64_gt(dw, float64(-2.147483649e+09)) == 0 {
		goto cl
	}
	if base.F64_lt(dw, float64(2.147483648e+09)) == 0 {
		goto cl
	}
	tf = base.I32_trunc_sat_f64_s(dw)
l9:
	at = tf
ma:
	if at < te {
		at = at << 1
		goto ma
	}
	if uint32(at) < 8193 {
		goto mb
	}
	Mk = Fn3718(m, at, 0)
	a = m.M
	cC = Mk
aj:
	th = 2147483647
	if uint32(cC) < uint32(th) {
		goto mc
	}
	iQ = th
md:
	wM = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wM, float64(0)) != 0 {
		goto cm
	}
	Ms = 0
	ti = *(*int32)(unsafe.Add(a, _consts[68]))
	if ti == Ms {
		goto cm
	}
	tj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, tj+iQ, tj+base.I32_trunc_sat_f64_u(wM), ti)
cm:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Mt = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iQ)
	*(*int32)(unsafe.Add(a, _consts[69])) = at
l6:
	vD = 0
	*(*int64)(unsafe.Add(a, uint32(td)+8)) = vD
	*(*int64)(unsafe.Add(a, uint32(td))) = vD
	Mu = 0
	tk = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = tk + 2
	QA = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(tk+(c+base.I32_trunc_sat_f64_u(QA))))) = uint16(p)
	tl = b + 848
	Mv = *(*int32)(unsafe.Add(a, _consts[68]))
	tm = Mv + 1
	iR = *(*int32)(unsafe.Add(a, _consts[69]))
	if tm <= iR {
		goto me
	}
	if iR != 0 {
		goto mf
	}
	dx = float64(4096)
mg:
	if base.F64_gt(dx, float64(-2.147483649e+09)) == 0 {
		goto cn
	}
	if base.F64_lt(dx, float64(2.147483648e+09)) == 0 {
		goto cn
	}
	tn = base.I32_trunc_sat_f64_s(dx)
mh:
	au = tn
mi:
	if au < tm {
		au = au << 1
		goto mi
	}
	if uint32(au) < 8193 {
		goto mj
	}
	Mx = Fn3718(m, au, 0)
	a = m.M
	cD = Mx
ak:
	tp = 2147483647
	if uint32(cD) < uint32(tp) {
		goto mk
	}
	iT = tp
ml:
	wN = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wN, float64(0)) != 0 {
		goto co
	}
	MF = 0
	tq = *(*int32)(unsafe.Add(a, _consts[68]))
	if tq == MF {
		goto co
	}
	tr = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, tr+iT, tr+base.I32_trunc_sat_f64_u(wN), tq)
co:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	MG = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iT)
	*(*int32)(unsafe.Add(a, _consts[69])) = au
me:
	vE = 0
	*(*int64)(unsafe.Add(a, uint32(tl)+8)) = vE
	*(*int64)(unsafe.Add(a, uint32(tl))) = vE
	MH = 0
	QB = *(*float64)(unsafe.Add(a, _consts[67]))
	MI = *(*int32)(unsafe.Add(a, _consts[68]))
	MJ = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QB)+MI))) = uint8(MJ)
	ts = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ts + 1
	tt = b + 848
	tu = ts + 3
	iU = *(*int32)(unsafe.Add(a, _consts[69]))
	if tu <= iU {
		goto mm
	}
	if iU != 0 {
		goto mn
	}
	dy = float64(4096)
mo:
	if base.F64_gt(dy, float64(-2.147483649e+09)) == 0 {
		goto cp
	}
	if base.F64_lt(dy, float64(2.147483648e+09)) == 0 {
		goto cp
	}
	tv = base.I32_trunc_sat_f64_s(dy)
mp:
	av = tv
mq:
	if av < tu {
		av = av << 1
		goto mq
	}
	if uint32(av) < 8193 {
		goto mr
	}
	ML = Fn3718(m, av, 0)
	a = m.M
	cE = ML
al:
	tx = 2147483647
	if uint32(cE) < uint32(tx) {
		goto ms
	}
	iW = tx
mt:
	wO = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wO, float64(0)) != 0 {
		goto cq
	}
	MT = 0
	ty = *(*int32)(unsafe.Add(a, _consts[68]))
	if ty == MT {
		goto cq
	}
	tz = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, tz+iW, tz+base.I32_trunc_sat_f64_u(wO), ty)
cq:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	MU = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iW)
	*(*int32)(unsafe.Add(a, _consts[69])) = av
mm:
	vF = 0
	*(*int64)(unsafe.Add(a, uint32(tt)+8)) = vF
	*(*int64)(unsafe.Add(a, uint32(tt))) = vF
	MV = 0
	tA = *(*int32)(unsafe.Add(a, _consts[68]))
	tB = 2
	*(*int32)(unsafe.Add(a, _consts[68])) = tA + tB
	QC = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(tA+(c+base.I32_trunc_sat_f64_u(QC))))) = uint16(p)
	tC = b + 848
	MW = *(*int32)(unsafe.Add(a, _consts[68]))
	tD = MW + tB
	iX = *(*int32)(unsafe.Add(a, _consts[69]))
	if tD <= iX {
		goto mu
	}
	if iX != 0 {
		goto mv
	}
	dz = float64(4096)
mw:
	if base.F64_gt(dz, float64(-2.147483649e+09)) == 0 {
		goto cr
	}
	if base.F64_lt(dz, float64(2.147483648e+09)) == 0 {
		goto cr
	}
	tE = base.I32_trunc_sat_f64_s(dz)
mx:
	aw = tE
my:
	if aw < tD {
		aw = aw << 1
		goto my
	}
	if uint32(aw) < 8193 {
		goto mz
	}
	MY = Fn3718(m, aw, 0)
	a = m.M
	cF = MY
am:
	tG = 2147483647
	if uint32(cF) < uint32(tG) {
		goto mA
	}
	iZ = tG
mB:
	wP = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wP, float64(0)) != 0 {
		goto cs
	}
	M6 = 0
	tH = *(*int32)(unsafe.Add(a, _consts[68]))
	if tH == M6 {
		goto cs
	}
	tI = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, tI+iZ, tI+base.I32_trunc_sat_f64_u(wP), tH)
cs:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	M7 = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(iZ)
	*(*int32)(unsafe.Add(a, _consts[69])) = aw
mu:
	vG = 0
	*(*int64)(unsafe.Add(a, uint32(tC)+8)) = vG
	*(*int64)(unsafe.Add(a, uint32(tC))) = vG
	M8 = 0
	QD = *(*float64)(unsafe.Add(a, _consts[67]))
	tJ = *(*int32)(unsafe.Add(a, _consts[68]))
	tK = 65534
	if o < tK {
		goto mC
	}
	tL = tK
mD:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QD)+tJ))) = uint16(tL)
	M9 = 0
	tM = tJ + 2
	*(*int32)(unsafe.Add(a, _consts[68])) = tM
	QE = *(*float64)(unsafe.Add(a, _consts[72]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(tM)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fj
	Or = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Or
	e1 = b + 848
	tN = base.I32_trunc_sat_f64_u(QE)
	Fn3801(m, e1, tN, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	Os = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Os
	Fn3801(m, e1, tN, b+80)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, _consts[68]))
	tO = Na + 4
	i0 = *(*int32)(unsafe.Add(a, _consts[69]))
	if tO <= i0 {
		goto mE
	}
	if i0 != 0 {
		goto mF
	}
	dA = float64(4096)
mG:
	if base.F64_gt(dA, float64(-2.147483649e+09)) == 0 {
		goto ct
	}
	if base.F64_lt(dA, float64(2.147483648e+09)) == 0 {
		goto ct
	}
	tP = base.I32_trunc_sat_f64_s(dA)
mH:
	ax = tP
mI:
	if ax < tO {
		ax = ax << 1
		goto mI
	}
	if uint32(ax) < 8193 {
		goto mJ
	}
	Nc = Fn3718(m, ax, 0)
	a = m.M
	cG = Nc
an:
	tR = 2147483647
	if uint32(cG) < uint32(tR) {
		goto mK
	}
	i2 = tR
mL:
	wQ = *(*float64)(unsafe.Add(a, _consts[67]))
	if base.F64_eq(wQ, float64(0)) != 0 {
		goto cu
	}
	Nk = 0
	tS = *(*int32)(unsafe.Add(a, _consts[68]))
	if tS == Nk {
		goto cu
	}
	tT = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, tT+i2, tT+base.I32_trunc_sat_f64_u(wQ), tS)
cu:
	*(*int64)(unsafe.Add(a, _consts[70])) = 195
	Nl = 0
	*(*float64)(unsafe.Add(a, _consts[67])) = base.F64_convert_i32_u(i2)
	*(*int32)(unsafe.Add(a, _consts[69])) = ax
mE:
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = vH
	*(*int64)(unsafe.Add(a, uint32(e1))) = vH
	Nm = 0
	QF = *(*float64)(unsafe.Add(a, _consts[67]))
	Nn = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QF)+Nn))) = Nm
	No = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = No + 4
mM:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	QK = *(*float64)(unsafe.Add(a, _consts[71]))
	t6 = base.I32_trunc_sat_f64_u(QK)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(t6)
	je = base.F64_convert_i32_s(l)
	if -1 < l {
		e3 = l
		goto mN
	}
	if base.F64_gt(je, float64(0)) != 0 {
		goto mO
	}
	t7 = 0
mP:
	e3 = t7
mN:
	if 2147483646 < uint32(e3) {
		goto cv
	}
	if base.F64_ne(je, base.F64_convert_i32_u(e3)) != 0 {
		goto cv
	}
	NE = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(NE)
	vL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vL
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ov
	Fn3793(m, t6, e3, b+16)
	a = m.M
	goto a
jx:
	IJ = 0
	eI = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = eI + 1
	if 65535 < eI {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if 0 < o {
		goto mQ
	}
	dj = float64(0)
mR:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dj
	wx = float64(0)
	if base.F64_gt(dj, wx)|base.F64_lt(dj, wx) != 0 {
		p = eI
		fq = dj
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if k != -1 {
		goto mS
	}
	jc = float64(0)
mT:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = jc
	p = eI
	fq = jc
	goto W
jB:
	II = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = h5 + 1
	if h5 < 65536 {
		p = h5
		fq = float64(0)
		goto W
	}
	goto av
d:
	r = bh
	goto c
jz:
	HS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if HS != 0 {
		goto mU
	}
	r = 65535
	goto c
jy:
	HR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 65535 < HR {
		goto mV
	}
	qn = 1
mW:
	r = qn
	goto c
mV:
	qn = 2
	goto mW
mU:
	PZ = *(*float64)(unsafe.Add(a, _consts[66]))
	HT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(eF+base.I32_trunc_sat_f64_u(PZ)+HT<<3)))
	if 65535 < HU {
		goto mX
	}
	qo = 1
mY:
	r = qo
	goto c
mX:
	qo = 2
	goto mY
jA:
	if eG&253 == 5 {
		r = 0
		goto c
	}
	switch eG + -6 {
	case 0, 3:
		goto mZ
	default:
		bh = 0
		goto d
	case 2:
		goto m0
	case 4:
	}
	qx = 0
	qy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if qy == qx {
		bh = qx
		goto d
	}
	HX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	HY = Fn1745(m, HX)
	a = m.M
	qz = HY * qy
	qA = 65535
	if qz < qA {
		goto m1
	}
	qB = qA
m2:
	bh = qB
	goto d
mZ:
	qs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qs == -1 {
		bh = 0
		goto d
	}
	hU = qs
	qt = 0
m3:
	HW = Fn1745(m, hU)
	a = m.M
	qu = HW + qt
	qv = 65535
	if qu < qv {
		goto m4
	}
	hV = qv
m5:
	P1 = *(*float64)(unsafe.Add(a, _consts[65]))
	qw = *(*int32)(unsafe.Add(a, uint32(eF+hU*24+base.I32_trunc_sat_f64_u(P1))+16))
	if qw != -1 {
		hU = qw
		qt = hV
		goto m3
	}
	bh = hV
	goto d
m0:
	qp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qp == -1 {
		goto cw
	}
	hS = qp
	hT = 65535
m6:
	qq = Fn1745(m, hS)
	a = m.M
	if qq < hT {
		goto m7
	}
	eH = hT
m8:
	P0 = *(*float64)(unsafe.Add(a, _consts[65]))
	qr = *(*int32)(unsafe.Add(a, uint32(eF+hS*24+base.I32_trunc_sat_f64_u(P0))+16))
	if qr != -1 {
		hS = qr
		hT = eH
		goto m6
	}
	if eH == 65535 {
		goto cw
	}
	di = base.F64_convert_i32_s(eH)
m9:
	if base.F64_gt(di, float64(-2.147483649e+09)) == 0 {
		goto cx
	}
	if base.F64_lt(di, float64(2.147483648e+09)) == 0 {
		goto cx
	}
	r = base.I32_trunc_sat_f64_s(di)
	goto c
cw:
	di = float64(0)
	goto m9
m7:
	eH = qq
	goto m8
cx:
	HV = Fn3705(m, di)
	a = m.M
	r = HV
	goto c
m4:
	hV = qu
	goto m5
m1:
	qB = qz
	goto m2
jC:
	qM = b + 848
	Ih = 0
	Ii = m.G0
	qN = 64
	f = Ii - qN
	m.G0 = f
	P6 = *(*float64)(unsafe.Add(a, _consts[72]))
	Ij = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(Ij)
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fe
	Oe = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Oe
	hZ = f + 48
	qO = base.I32_trunc_sat_f64_u(P6)
	Fn3801(m, hZ, qO, f+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fe
	Of = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = Of
	Fn3801(m, hZ, qO, f)
	a = m.M
	qP = 4
	Fn1609(m, hZ, qP)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, _consts[1]))
	P7 = *(*float64)(unsafe.Add(a, _consts[67]))
	Il = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(Ik+base.I32_trunc_sat_f64_u(P7)+Il))) = Ih
	vc = 0
	*(*int64)(unsafe.Add(a, uint32(qM))) = vc
	*(*int64)(unsafe.Add(a, uint32(qM)+8)) = vc
	Im = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Im + qP
	m.G0 = f + qN
	qQ = b + 848
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[68]))
	h0 = 4
	Ip = m.G0
	qR = 16
	h1 = Ip - qR
	m.G0 = h1
	Fn1609(m, h1, h0)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, _consts[1]))
	P8 = *(*float64)(unsafe.Add(a, _consts[67]))
	Ir = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(Iq+base.I32_trunc_sat_f64_u(P8)+Ir))) = Io + h0
	vd = 0
	*(*int64)(unsafe.Add(a, uint32(qQ))) = vd
	*(*int64)(unsafe.Add(a, uint32(qQ)+8)) = vd
	Is = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Is + h0
	m.G0 = h1 + qR
	goto bO
mQ:
	dj = float64(1)
	goto mR
mS:
	jc = float64(1)
	goto mT
bT:
	if base.F64_lt(bH, float64(0)) != 0 {
		goto na
	}
	q5 = 2147483647
nb:
	if base.F64_ne(bH, bH) != 0 {
		goto nc
	}
	q6 = q5
nd:
	ag = q6
	goto kj
na:
	q5 = -2147483648
	goto nb
nc:
	q6 = 0
	goto nd
kk:
	Fn2174(m, b+784, ag)
	a = m.M
	KD = m.ExcPending
	if KD != 0 {
		goto b
	}
	if et == 0 {
		goto ne
	}
	sh = b + 848
	KE = 13
	KF = 0
	KG = m.G0
	si = 16
	iv = KG - si
	m.G0 = iv
	sj = 1
	Fn1609(m, iv, sj)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, _consts[1]))
	Qn = *(*float64)(unsafe.Add(a, _consts[67]))
	KI = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(KH+base.I32_trunc_sat_f64_u(Qn)+KI))) = uint8(KE)
	vs = 0
	*(*int64)(unsafe.Add(a, uint32(sh))) = vs
	*(*int64)(unsafe.Add(a, uint32(sh)+8)) = vs
	KJ = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = KJ + sj
	m.G0 = iv + si
	sk = b + 848
	KK = 0
	KL = m.G0
	sl = 16
	iw = KL - sl
	m.G0 = iw
	sm = 2
	Fn1609(m, iw, sm)
	a = m.M
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(sk))) = vt
	*(*int64)(unsafe.Add(a, uint32(sk)+8)) = vt
	sn = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = sn + sm
	KM = *(*int32)(unsafe.Add(a, _consts[1]))
	Qo = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(sn+(KM+base.I32_trunc_sat_f64_u(Qo))))) = uint16(p)
	m.G0 = iw + sl
	so = b + 848
	KN = 0
	KO = *(*int32)(unsafe.Add(a, _consts[68]))
	KP = m.G0
	sp = 16
	ix = KP - sp
	m.G0 = ix
	sq = 4
	Fn1609(m, ix, sq)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Qp = *(*float64)(unsafe.Add(a, _consts[67]))
	KR = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(KQ+base.I32_trunc_sat_f64_u(Qp)+KR))) = KO + 8
	vu = 0
	*(*int64)(unsafe.Add(a, uint32(so))) = vu
	*(*int64)(unsafe.Add(a, uint32(so)+8)) = vu
	KS = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = KS + sq
	m.G0 = ix + sp
	sr = b + 848
	KT = 0
	KU = m.G0
	ss = 64
	g = KU - ss
	m.G0 = g
	Qq = *(*float64)(unsafe.Add(a, _consts[72]))
	KV = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(KV)
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fh
	On = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = On
	iy = g + 48
	st = base.I32_trunc_sat_f64_u(Qq)
	Fn3801(m, iy, st, g+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	Oo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = Oo
	Fn3801(m, iy, st, g)
	a = m.M
	su = 4
	Fn1609(m, iy, su)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, _consts[1]))
	Qr = *(*float64)(unsafe.Add(a, _consts[67]))
	KX = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(KW+base.I32_trunc_sat_f64_u(Qr)+KX))) = KT
	vv = 0
	*(*int64)(unsafe.Add(a, uint32(sr))) = vv
	*(*int64)(unsafe.Add(a, uint32(sr)+8)) = vv
	KY = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = KY + su
	m.G0 = g + ss
	goto cc
bU:
	IO = Fn3705(m, dk)
	a = m.M
	q9 = IO
	goto ko
km:
	dk = base.F64_convert_i32_s(h6)
	goto kn
kq:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[74]))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ra<<1)+uint32(_consts[5]))))
	h7 = ra * 12
	bi = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[6])))
	IQ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[7])))
	if uint32(IQ) <= uint32(bi) {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[6]))) = bi + eJ
	IR = 0
	IS = *(*int32)(unsafe.Add(a, _consts[8]))
	IT = 254
	*(*uint8)(unsafe.Add(a, uint32(IS+int32(uint32(bi)>>4)))) = uint8(IT)
	if eJ == IR {
		cq = bi
		goto X
	}
	IU = 0
	IV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, IV+bi, IU, eJ)
	cq = bi
	goto X
nf:
	IW = Fn3718(m, eJ, 0)
	a = m.M
	cq = IW
	goto X
kr:
	h8 = cq
	goto ks
bW:
	I2 = Fn3705(m, dl)
	a = m.M
	rh = I2
	goto kw
ku:
	dl = base.F64_convert_i32_s(h9)
	goto kv
ky:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[74]))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ri<<1)+uint32(_consts[5]))))
	ia = ri * 12
	bj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[6])))
	I4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[7])))
	if uint32(I4) <= uint32(bj) {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[6]))) = bj + eK
	I5 = 0
	I6 = *(*int32)(unsafe.Add(a, _consts[8]))
	I7 = 254
	*(*uint8)(unsafe.Add(a, uint32(I6+int32(uint32(bj)>>4)))) = uint8(I7)
	if eK == I5 {
		cr = bj
		goto Y
	}
	I8 = 0
	I9 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, I9+bj, I8, eK)
	cr = bj
	goto Y
ng:
	Ja = Fn3718(m, eK, 0)
	a = m.M
	cr = Ja
	goto Y
kz:
	ib = cr
	goto kA
kC:
	ro = -1
	goto kD
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = jd
	Jf = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(Jf)
	ff = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Oi
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ok
	Fn1775(m, b+832, b+192, b+176, b+160)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto b
	}
	goto kE
bZ:
	Jj = Fn3705(m, dm)
	a = m.M
	rr = Jj
	goto kI
kG:
	dm = base.F64_convert_i32_s(ic)
	goto kH
kK:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[74]))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(rs<<1)+uint32(_consts[5]))))
	id = rs * 12
	bk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[6])))
	Jl = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[7])))
	if uint32(Jl) <= uint32(bk) {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[6]))) = bk + eM
	Jm = 0
	Jn = *(*int32)(unsafe.Add(a, _consts[8]))
	Jo = 254
	*(*uint8)(unsafe.Add(a, uint32(Jn+int32(uint32(bk)>>4)))) = uint8(Jo)
	if eM == Jm {
		cs = bk
		goto Z
	}
	Jp = 0
	Jq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Jq+bk, Jp, eM)
	cs = bk
	goto Z
nh:
	Jr = Fn3718(m, eM, 0)
	a = m.M
	cs = Jr
	goto Z
kL:
	ie = cs
	goto kM
b1:
	Jx = Fn3705(m, dn)
	a = m.M
	rz = Jx
	goto kQ
kO:
	dn = base.F64_convert_i32_s(ig)
	goto kP
kS:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[74]))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(rA<<1)+uint32(_consts[5]))))
	ih = rA * 12
	bl = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[6])))
	Jz = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[7])))
	if uint32(Jz) <= uint32(bl) {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[6]))) = bl + eN
	JA = 0
	JB = *(*int32)(unsafe.Add(a, _consts[8]))
	JC = 254
	*(*uint8)(unsafe.Add(a, uint32(JB+int32(uint32(bl)>>4)))) = uint8(JC)
	if eN == JA {
		ct = bl
		goto aa
	}
	JD = 0
	JE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, JE+bl, JD, eN)
	ct = bl
	goto aa
ni:
	JF = Fn3718(m, eN, 0)
	a = m.M
	ct = JF
	goto aa
kT:
	ii = ct
	goto kU
b3:
	JK = Fn3705(m, do)
	a = m.M
	rH = JK
	goto kY
kW:
	do = base.F64_convert_i32_s(ij)
	goto kX
k0:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[74]))))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(rI<<1)+uint32(_consts[5]))))
	ik = rI * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[6])))
	JM = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[7])))
	if uint32(JM) <= uint32(bm) {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[6]))) = bm + eO
	JN = 0
	JO = *(*int32)(unsafe.Add(a, _consts[8]))
	JP = 254
	*(*uint8)(unsafe.Add(a, uint32(JO+int32(uint32(bm)>>4)))) = uint8(JP)
	if eO == JN {
		cu = bm
		goto ab
	}
	JQ = 0
	JR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, JR+bm, JQ, eO)
	cu = bm
	goto ab
nj:
	JS = Fn3718(m, eO, 0)
	a = m.M
	cu = JS
	goto ab
k1:
	il = cu
	goto k2
b5:
	JY = Fn3705(m, dp)
	a = m.M
	rQ = JY
	goto k6
k4:
	dp = base.F64_convert_i32_s(im)
	goto k5
k8:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+7)>>3))+uint32(_consts[74]))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<1)+uint32(_consts[5]))))
	in = rR * 12
	bn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[6])))
	J0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[7])))
	if uint32(J0) <= uint32(bn) {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[6]))) = bn + eP
	J1 = 0
	J2 = *(*int32)(unsafe.Add(a, _consts[8]))
	J3 = 254
	*(*uint8)(unsafe.Add(a, uint32(J2+int32(uint32(bn)>>4)))) = uint8(J3)
	if eP == J1 {
		cv = bn
		goto ac
	}
	J4 = 0
	J5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, J5+bn, J4, eP)
	cv = bn
	goto ac
nk:
	J6 = Fn3718(m, eP, 0)
	a = m.M
	cv = J6
	goto ac
k9:
	io = cv
	goto la
lb:
	rX = o
	goto lc
b7:
	if base.F64_lt(aA, float64(0)) != 0 {
		goto nl
	}
	rY = 2147483647
nm:
	if base.F64_ne(aA, aA) != 0 {
		goto nn
	}
	rZ = rY
no:
	r0 = rZ
	goto lh
ld:
	wF = wE
	goto le
lf:
	aA = wE
	goto lg
nl:
	rY = -2147483648
	goto nm
nn:
	rZ = 0
	goto no
b8:
	Kc = Fn3705(m, dq)
	a = m.M
	r3 = Kc
	goto ll
lj:
	dq = base.F64_convert_i32_s(ip)
	goto lk
ln:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+7)>>3))+uint32(_consts[74]))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(r4<<1)+uint32(_consts[5]))))
	iq = r4 * 12
	bo = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[6])))
	Ke = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[7])))
	if uint32(Ke) <= uint32(bo) {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[6]))) = bo + eQ
	Kf = 0
	Kg = *(*int32)(unsafe.Add(a, _consts[8]))
	Kh = 254
	*(*uint8)(unsafe.Add(a, uint32(Kg+int32(uint32(bo)>>4)))) = uint8(Kh)
	if eQ == Kf {
		cw = bo
		goto ad
	}
	Ki = 0
	Kj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Kj+bo, Ki, eQ)
	cw = bo
	goto ad
np:
	Kk = Fn3718(m, eQ, 0)
	a = m.M
	cw = Kk
	goto ad
lo:
	ir = cw
	goto lp
ca:
	Kp = Fn3705(m, dr)
	a = m.M
	sc = Kp
	goto lt
lr:
	dr = base.F64_convert_i32_s(is)
	goto ls
lv:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+7)>>3))+uint32(_consts[74]))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(sd<<1)+uint32(_consts[5]))))
	it = sd * 12
	bp = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[6])))
	Kr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[7])))
	if uint32(Kr) <= uint32(bp) {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[6]))) = bp + eS
	Ks = 0
	Kt = *(*int32)(unsafe.Add(a, _consts[8]))
	Ku = 254
	*(*uint8)(unsafe.Add(a, uint32(Kt+int32(uint32(bp)>>4)))) = uint8(Ku)
	if eS == Ks {
		cx = bp
		goto ae
	}
	Kv = 0
	Kw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Kw+bp, Kv, eS)
	cx = bp
	goto ae
nq:
	Kx = Fn3718(m, eS, 0)
	a = m.M
	cx = Kx
	goto ae
lw:
	iu = cx
	goto lx
ne:
	sv = b + 848
	KZ = 31
	K0 = 0
	K1 = m.G0
	sw = 16
	iz = K1 - sw
	m.G0 = iz
	sx = 1
	Fn1609(m, iz, sx)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, _consts[1]))
	Qs = *(*float64)(unsafe.Add(a, _consts[67]))
	K3 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(K2+base.I32_trunc_sat_f64_u(Qs)+K3))) = uint8(KZ)
	vw = 0
	*(*int64)(unsafe.Add(a, uint32(sv))) = vw
	*(*int64)(unsafe.Add(a, uint32(sv)+8)) = vw
	K4 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = K4 + sx
	m.G0 = iz + sw
	sy = b + 848
	K5 = 0
	K6 = m.G0
	sz = 16
	iA = K6 - sz
	m.G0 = iA
	sA = 2
	Fn1609(m, iA, sA)
	a = m.M
	vx = 0
	*(*int64)(unsafe.Add(a, uint32(sy))) = vx
	*(*int64)(unsafe.Add(a, uint32(sy)+8)) = vx
	sB = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = sB + sA
	K7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Qt = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(sB+(K7+base.I32_trunc_sat_f64_u(Qt))))) = uint16(p)
	m.G0 = iA + sz
	sC = b + 848
	K8 = 0
	K9 = m.G0
	sD = 64
	h = K9 - sD
	m.G0 = h
	Qu = *(*float64)(unsafe.Add(a, _consts[72]))
	La = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(La)
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fi
	Op = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Op
	iB = h + 48
	sE = base.I32_trunc_sat_f64_u(Qu)
	Fn3801(m, iB, sE, h+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fi
	Oq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = Oq
	Fn3801(m, iB, sE, h)
	a = m.M
	sF = 4
	Fn1609(m, iB, sF)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, _consts[1]))
	Qv = *(*float64)(unsafe.Add(a, _consts[67]))
	Lc = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(Lb+base.I32_trunc_sat_f64_u(Qv)+Lc))) = K8
	vy = 0
	*(*int64)(unsafe.Add(a, uint32(sC))) = vy
	*(*int64)(unsafe.Add(a, uint32(sC)+8)) = vy
	Ld = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Ld + sF
	m.G0 = h + sD
	goto cc
cd:
	Lg = Fn3705(m, ds)
	a = m.M
	sI = Lg
	goto lC
lA:
	ds = base.F64_convert_i32_s(iC)
	goto lB
lE:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[74]))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(sJ<<1)+uint32(_consts[5]))))
	iD = sJ * 12
	bq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[6])))
	Li = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	if uint32(Li) <= uint32(bq) {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[6]))) = bq + eT
	Lj = 0
	Lk = *(*int32)(unsafe.Add(a, _consts[8]))
	Ll = 254
	*(*uint8)(unsafe.Add(a, uint32(Lk+int32(uint32(bq)>>4)))) = uint8(Ll)
	if eT == Lj {
		cy = bq
		goto af
	}
	Lm = 0
	Ln = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Ln+bq, Lm, eT)
	cy = bq
	goto af
nr:
	Lo = Fn3718(m, eT, 0)
	a = m.M
	cy = Lo
	goto af
lF:
	iE = cy
	goto lG
cf:
	Lu = Fn3705(m, dt)
	a = m.M
	sQ = Lu
	goto lK
lI:
	dt = base.F64_convert_i32_s(iF)
	goto lJ
lM:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+7)>>3))+uint32(_consts[74]))))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(sR<<1)+uint32(_consts[5]))))
	iG = sR * 12
	br = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[6])))
	Lw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[7])))
	if uint32(Lw) <= uint32(br) {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[6]))) = br + eU
	Lx = 0
	Ly = *(*int32)(unsafe.Add(a, _consts[8]))
	Lz = 254
	*(*uint8)(unsafe.Add(a, uint32(Ly+int32(uint32(br)>>4)))) = uint8(Lz)
	if eU == Lx {
		cz = br
		goto ag
	}
	LA = 0
	LB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, LB+br, LA, eU)
	cz = br
	goto ag
ns:
	LC = Fn3718(m, eU, 0)
	a = m.M
	cz = LC
	goto ag
lN:
	iH = cz
	goto lO
ch:
	LH = Fn3705(m, du)
	a = m.M
	sZ = LH
	goto lS
lQ:
	du = base.F64_convert_i32_s(iI)
	goto lR
lU:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+7)>>3))+uint32(_consts[74]))))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(s0<<1)+uint32(_consts[5]))))
	iJ = s0 * 12
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[6])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[7])))
	if uint32(LJ) <= uint32(bs) {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[6]))) = bs + eV
	LK = 0
	LL = *(*int32)(unsafe.Add(a, _consts[8]))
	LM = 254
	*(*uint8)(unsafe.Add(a, uint32(LL+int32(uint32(bs)>>4)))) = uint8(LM)
	if eV == LK {
		cA = bs
		goto ah
	}
	LN = 0
	LO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, LO+bs, LN, eV)
	cA = bs
	goto ah
nt:
	LP = Fn3718(m, eV, 0)
	a = m.M
	cA = LP
	goto ah
lV:
	iK = cA
	goto lW
lX:
	tU = b + 848
	Np = 14
	Nq = 0
	Nr = m.G0
	tV = 16
	i3 = Nr - tV
	m.G0 = i3
	tW = 1
	Fn1609(m, i3, tW)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, _consts[1]))
	QG = *(*float64)(unsafe.Add(a, _consts[67]))
	Nt = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*uint8)(unsafe.Add(a, uint32(Ns+base.I32_trunc_sat_f64_u(QG)+Nt))) = uint8(Np)
	vI = 0
	*(*int64)(unsafe.Add(a, uint32(tU))) = vI
	*(*int64)(unsafe.Add(a, uint32(tU)+8)) = vI
	Nu = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = Nu + tW
	m.G0 = i3 + tV
	tX = b + 848
	Nv = 0
	Nw = m.G0
	tY = 16
	i4 = Nw - tY
	m.G0 = i4
	tZ = 2
	Fn1609(m, i4, tZ)
	a = m.M
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(tX))) = vJ
	*(*int64)(unsafe.Add(a, uint32(tX)+8)) = vJ
	t0 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = t0 + tZ
	Nx = *(*int32)(unsafe.Add(a, _consts[1]))
	QH = *(*float64)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(t0+(Nx+base.I32_trunc_sat_f64_u(QH))))) = uint16(p)
	m.G0 = i4 + tY
	t1 = b + 848
	if k == 1 {
		goto nu
	}
	t2 = ag
nv:
	Ny = 0
	Nz = m.G0
	t3 = 64
	i = Nz - t3
	m.G0 = i
	QI = *(*float64)(unsafe.Add(a, _consts[72]))
	NA = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(NA)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fk
	Ot = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Ot
	i5 = i + 48
	t4 = base.I32_trunc_sat_f64_u(QI)
	Fn3801(m, i5, t4, i+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(t2)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fk
	Ou = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = Ou
	Fn3801(m, i5, t4, i)
	a = m.M
	t5 = 4
	Fn1609(m, i5, t5)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, _consts[1]))
	QJ = *(*float64)(unsafe.Add(a, _consts[67]))
	NC = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(NB+base.I32_trunc_sat_f64_u(QJ)+NC))) = Ny
	vK = 0
	*(*int64)(unsafe.Add(a, uint32(t1))) = vK
	*(*int64)(unsafe.Add(a, uint32(t1)+8)) = vK
	ND = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ND + t5
	m.G0 = i + t3
	goto mM
cj:
	LX = Fn3705(m, dv)
	a = m.M
	s7 = LX
	goto l1
lZ:
	dv = base.F64_convert_i32_s(iL)
	goto l0
l3:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[74]))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(s8<<1)+uint32(_consts[5]))))
	iM = s8 * 12
	bt = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[6])))
	LZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[7])))
	if uint32(LZ) <= uint32(bt) {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[6]))) = bt + eW
	L0 = 0
	L4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Ma = 254
	*(*uint8)(unsafe.Add(a, uint32(L4+int32(uint32(bt)>>4)))) = uint8(Ma)
	if eW == L0 {
		cB = bt
		goto ai
	}
	Mb = 0
	Mc = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Mc+bt, Mb, eW)
	cB = bt
	goto ai
nw:
	Md = Fn3718(m, eW, 0)
	a = m.M
	cB = Md
	goto ai
l4:
	iN = cB
	goto l5
cl:
	Mj = Fn3705(m, dw)
	a = m.M
	tf = Mj
	goto l9
l7:
	dw = base.F64_convert_i32_s(iO)
	goto l8
mb:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[74]))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(tg<<1)+uint32(_consts[5]))))
	iP = tg * 12
	bu = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[6])))
	Ml = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[7])))
	if uint32(Ml) <= uint32(bu) {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[6]))) = bu + eX
	Mm = 0
	Mn = *(*int32)(unsafe.Add(a, _consts[8]))
	Mo = 254
	*(*uint8)(unsafe.Add(a, uint32(Mn+int32(uint32(bu)>>4)))) = uint8(Mo)
	if eX == Mm {
		cC = bu
		goto aj
	}
	Mp = 0
	Mq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Mq+bu, Mp, eX)
	cC = bu
	goto aj
nx:
	Mr = Fn3718(m, eX, 0)
	a = m.M
	cC = Mr
	goto aj
mc:
	iQ = cC
	goto md
cn:
	Mw = Fn3705(m, dx)
	a = m.M
	tn = Mw
	goto mh
mf:
	dx = base.F64_convert_i32_s(iR)
	goto mg
mj:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[74]))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(to<<1)+uint32(_consts[5]))))
	iS = to * 12
	bv = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[6])))
	My = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[7])))
	if uint32(My) <= uint32(bv) {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[6]))) = bv + eY
	Mz = 0
	MA = *(*int32)(unsafe.Add(a, _consts[8]))
	MB = 254
	*(*uint8)(unsafe.Add(a, uint32(MA+int32(uint32(bv)>>4)))) = uint8(MB)
	if eY == Mz {
		cD = bv
		goto ak
	}
	MC = 0
	MD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, MD+bv, MC, eY)
	cD = bv
	goto ak
ny:
	ME = Fn3718(m, eY, 0)
	a = m.M
	cD = ME
	goto ak
mk:
	iT = cD
	goto ml
cp:
	MK = Fn3705(m, dy)
	a = m.M
	tv = MK
	goto mp
mn:
	dy = base.F64_convert_i32_s(iU)
	goto mo
mr:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[74]))))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(tw<<1)+uint32(_consts[5]))))
	iV = tw * 12
	bw = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[6])))
	MM = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[7])))
	if uint32(MM) <= uint32(bw) {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[6]))) = bw + eZ
	MN = 0
	MO = *(*int32)(unsafe.Add(a, _consts[8]))
	MP = 254
	*(*uint8)(unsafe.Add(a, uint32(MO+int32(uint32(bw)>>4)))) = uint8(MP)
	if eZ == MN {
		cE = bw
		goto al
	}
	MQ = 0
	MR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, MR+bw, MQ, eZ)
	cE = bw
	goto al
nz:
	MS = Fn3718(m, eZ, 0)
	a = m.M
	cE = MS
	goto al
ms:
	iW = cE
	goto mt
cr:
	MX = Fn3705(m, dz)
	a = m.M
	tE = MX
	goto mx
mv:
	dz = base.F64_convert_i32_s(iX)
	goto mw
mz:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[74]))))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(tF<<1)+uint32(_consts[5]))))
	iY = tF * 12
	bx = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[6])))
	MZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[7])))
	if uint32(MZ) <= uint32(bx) {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[6]))) = bx + e0
	M0 = 0
	M1 = *(*int32)(unsafe.Add(a, _consts[8]))
	M2 = 254
	*(*uint8)(unsafe.Add(a, uint32(M1+int32(uint32(bx)>>4)))) = uint8(M2)
	if e0 == M0 {
		cF = bx
		goto am
	}
	M3 = 0
	M4 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, M4+bx, M3, e0)
	cF = bx
	goto am
nA:
	M5 = Fn3718(m, e0, 0)
	a = m.M
	cF = M5
	goto am
mA:
	iZ = cF
	goto mB
mC:
	tL = o
	goto mD
ct:
	Nb = Fn3705(m, dA)
	a = m.M
	tP = Nb
	goto mH
mF:
	dA = base.F64_convert_i32_s(i0)
	goto mG
mJ:
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[74]))))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(tQ<<1)+uint32(_consts[5]))))
	i1 = tQ * 12
	by = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[6])))
	Nd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[7])))
	if uint32(Nd) <= uint32(by) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[6]))) = by + e2
	Ne = 0
	Nf = *(*int32)(unsafe.Add(a, _consts[8]))
	Ng = 254
	*(*uint8)(unsafe.Add(a, uint32(Nf+int32(uint32(by)>>4)))) = uint8(Ng)
	if e2 == Ne {
		cG = by
		goto an
	}
	Nh = 0
	Ni = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, Ni+by, Nh, e2)
	cG = by
	goto an
nB:
	Nj = Fn3718(m, e2, 0)
	a = m.M
	cG = Nj
	goto an
mK:
	i2 = cG
	goto mL
nu:
	t2 = l
	goto nv
mO:
	t7 = -1
	goto mP
cv:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = je
	NF = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(NF)
	fl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fl
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Ox
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Oz
	Fn1775(m, b+832, b+64, b+48, b+32)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto b
	}
	goto a
	goto a
}
