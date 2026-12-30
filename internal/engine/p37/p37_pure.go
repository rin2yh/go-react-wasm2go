package p37

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p36"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bv, b, P, bw, bx, by, bz, bA, bB, F, bC, bD, bE, bF, Q, R int32
	var S, G, t, bG, bH, bI, p, u, T, bJ, U, bK, H, V, W, bL int32
	var bM, X, bN, bO, bP, bQ, bR, bS, Y, Z, aa, I, v, bT, bU, bV int32
	var q, w, ab, bW, ac, bX, J, ad, ae, bY, bZ, af, b0, b1, b2, b3 int32
	var b4, b5, ag, ah, ai, K, x, b6, b7, b8, r, y, aj, b9, ak, ca int32
	var L, al, am, cb, cc, an, cd, ce, cf, cg, ch, ci, ao, ap, aq, N int32
	var z, cj, ck, cl, s, A, ar, cm, as, cn, O, at, au, co, cp, av int32
	var cq, cr, cs int32
	var aw, ct, cu, ax, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, ay, az, aA, aB, aC, aD, aE, B, aF, k, aG, aH, aI, cI, c int64
	var cJ, cK, cL, cM, cN, cO, aJ, cP, cQ, aK, aL, aM, aN, aO, aP, aQ int64
	var C, aR, l, aS, aT, aU, cR, aV, aW, d, cS, cT, cU, cV, aX, cW int64
	var cX, aY, aZ, a0, a1, a2, a3, a4, D, a5, n, a6, a7, a8, cY, a9 int64
	var ba, e, cZ, c0, c1, c2, bb, c3, c4, bc, bd, be, bf, bg, bh, bi int64
	var E, bj, o, bk, bl, bm, c5, bn, bo, f, c6, c7, c8, c9 int64
	var da, g, bp, bq, h, br, bs, i, bt, bu, j float64
	bv = m.G0
	b = bv - 5552
	m.G0 = b
	P = 33030144
	if uint32(P) <= uint32(b+1408) {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bw-(b+1408)) < 131073 {
		goto h
	}
	Fn935(m, b+1408)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aw
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cu
	if uint32(P) <= uint32(b+3504) {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(by-(b+3504)) < 131073 {
		goto i
	}
	Fn935(m, b+3504)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
i:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ax
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	Fn2643(m, b+3472, b+800, 72672, 1200608)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if cx != 1 {
		goto t
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	if base.F64_eq(da, float64(9)) != 0 {
		F = b + 3456
		goto u
	}
t:
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	Fn2643(m, b+3488, b+784, 94816, 1200680)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	F = b + 3488
u:
	cA = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	bC = Fn2624(m, b+768, 88256, 4)
	a = m.M
	if bC != 0 {
		goto v
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	bD = Fn2624(m, b+560, 88264, 4)
	a = m.M
	if bD != 0 {
		goto w
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	bE = Fn2624(m, b+352, 88272, 4)
	a = m.M
	if bE != 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = 72
	R = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	G = R * 12
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(bG) <= uint32(t) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = t + S
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(t)>>4)))) = uint8(Q)
	p = t
z:
	u = bF + p
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	ay = 4646641692097642496
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	T = b + 144
	g = *(*float64)(unsafe.Add(a, uint32(T)))
	aA = *(*int64)(unsafe.Add(a, uint32(T)+8))
	aB = aA + -1
	if 3 < uint64(aB) {
		goto c
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto A
	}
	aC = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aC) {
		goto B
	}
	aD = aC
C:
	B = aD
j:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	X = bM + p
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	if B == 0 {
		goto D
	}
	aF = B
E:
	*(*int64)(unsafe.Add(a, uint32(X+bL)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	aG = 4646641692097642496
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(p)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	cI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	Fn798(m, b+1392, b+128, b+112, b+96, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	Fn1015(m, b+864, b+64, b+48, b+32, b+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	Fn2530(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	m.G0 = b + 5552
	return
x:
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c2
	Fn2643(m, b+1392, b+336, 88272, 1380680)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(bb+-1) {
		goto F
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto b
	}
k:
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = 72
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[3]))))
	N = ap * 12
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4])))
	cj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	if uint32(cj) <= uint32(z) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[4]))) = z + aq
	ck = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(z)>>4)))) = uint8(ao)
	s = z
H:
	A = ci + s
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	bc = 4646694468655775744
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bc
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	ar = b + 304
	j = *(*float64)(unsafe.Add(a, uint32(ar)))
	be = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	bf = be + -1
	if 3 < uint64(bf) {
		goto d
	}
	switch base.I32_wrap_i64(bf) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	bg = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bg) {
		goto J
	}
	bh = bg
K:
	E = bh
l:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	av = cp + s
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	if E == 0 {
		goto L
	}
	bj = E
M:
	*(*int64)(unsafe.Add(a, uint32(av+co)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = o
	bk = 4646694468655775744
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(s)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c5
	Fn798(m, b+3504, b+288, b+272, b+256, b+240)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bo
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	Fn1015(m, b+1008, b+224, b+208, b+192, b+176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	Fn2530(m, b+160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cV
	Fn2643(m, b+1392, b+544, 88264, 1380608)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aX+-1) {
		goto N
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto b
	}
m:
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = 72
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[3]))))
	K = ah * 12
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	b6 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(b6) <= uint32(x) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = x + ai
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(x)>>4)))) = uint8(ag)
	r = x
P:
	y = b5 + r
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	aY = 4646676876469731328
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aj = b + 512
	i = *(*float64)(unsafe.Add(a, uint32(aj)))
	a0 = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	a1 = a0 + -1
	if 3 < uint64(a1) {
		goto e
	}
	switch base.I32_wrap_i64(a1) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	a2 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(a2) {
		goto R
	}
	a3 = a2
S:
	D = a3
n:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	an = cc + r
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	if D == 0 {
		goto T
	}
	a5 = D
U:
	*(*int64)(unsafe.Add(a, uint32(an+cb)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = n
	a6 = 4646676876469731328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(r)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a8
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	Fn798(m, b+3504, b+496, b+480, b+464, b+448)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ba
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	Fn1015(m, b+1152, b+432, b+416, b+400, b+384)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	Fn2530(m, b+368)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cO
	Fn2643(m, b+1392, b+752, 97168, 1380536)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aJ+-1) {
		goto V
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto f
	}
	goto b
y:
	bI = Fn2534(m, S, Q)
	a = m.M
	p = bI
	goto z
c:
	B = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
A:
	if base.F64_ge(g, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
W:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	W = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
X:
	B = base.I64_extend_i32_u(W) | -2212217395085312
	goto j
B:
	aD = 9221120237041090560
	goto C
o:
	bJ = 0
	U = Fn2512(m, bJ, 4)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	H = U + bK
	aE = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(g, float64(0))
	if uint64(aE) < 4294967296 {
		goto Y
	}
	V = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = V
	W = U
	goto X
Y:
	V = 1
	goto Z
D:
	aF = -2243003720663040
	goto E
f:
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = 72
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[3]))))
	I = Z * 12
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(bT) <= uint32(v) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = v + aa
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(v)>>4)))) = uint8(Y)
	q = v
ab:
	w = bS + q
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aK = 4646659284283686912
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aK
	ab = b + 720
	h = *(*float64)(unsafe.Add(a, uint32(ab)))
	aM = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto g
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ac
	}
	aO = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aO) {
		goto ad
	}
	aP = aO
ae:
	C = aP
p:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	af = bZ + q
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	if C == 0 {
		goto af
	}
	aR = C
ag:
	*(*int64)(unsafe.Add(a, uint32(af+bY)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = l
	aS = 4646659284283686912
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(q)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cR
	Fn798(m, b+3504, b+704, b+688, b+672, b+656)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aW
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	Fn1015(m, b+1296, b+640, b+624, b+608, b+592)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cT
	Fn2530(m, b+576)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aJ == 0 {
		goto f
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	bR = Fn2518(m, b+736)
	a = m.M
	if bR != 0 {
		goto b
	}
	goto f
aa:
	bV = Fn2534(m, aa, Y)
	a = m.M
	q = bV
	goto ab
g:
	C = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto p
ac:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
ah:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	ae = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ai:
	C = base.I64_extend_i32_u(ae) | -2212217395085312
	goto p
ad:
	aP = 9221120237041090560
	goto ae
q:
	bW = 0
	ac = Fn2512(m, bW, 4)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	J = ac + bX
	aQ = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(h, float64(0))
	if uint64(aQ) < 4294967296 {
		goto aj
	}
	ad = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	ae = ac
	goto ai
aj:
	ad = 1
	goto ak
af:
	aR = -2243003720663040
	goto ag
N:
	if aX == 0 {
		goto m
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cX
	b4 = Fn2518(m, b+528)
	a = m.M
	if b4 != 0 {
		goto b
	}
	goto m
O:
	b8 = Fn2534(m, ai, ag)
	a = m.M
	r = b8
	goto P
e:
	D = a0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
Q:
	if base.F64_ge(i, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
al:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	am = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
am:
	D = base.I64_extend_i32_u(am) | -2212217395085312
	goto n
R:
	a3 = 9221120237041090560
	goto S
r:
	b9 = 0
	ak = Fn2512(m, b9, 4)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	L = ak + ca
	a4 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(i, float64(0))
	if uint64(a4) < 4294967296 {
		goto an
	}
	al = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = al
	am = ak
	goto am
an:
	al = 1
	goto ao
T:
	a5 = -2243003720663040
	goto U
F:
	if bb == 0 {
		goto k
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c4
	ch = Fn2518(m, b+320)
	a = m.M
	if ch != 0 {
		goto b
	}
	goto k
G:
	cl = Fn2534(m, aq, ao)
	a = m.M
	s = cl
	goto H
d:
	E = be<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
ap:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aq:
	E = base.I64_extend_i32_u(au) | -2212217395085312
	goto l
J:
	bh = 9221120237041090560
	goto K
s:
	cm = 0
	as = Fn2512(m, cm, 4)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	O = as + cn
	bi = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(j, float64(0))
	if uint64(bi) < 4294967296 {
		goto ar
	}
	at = 2
as:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = at
	au = as
	goto aq
ar:
	at = 1
	goto as
L:
	bj = -2243003720663040
	goto M
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, b, aj, ak, h, g, e, i, al, am, t, an, ao, ap, u, aq int32
	var j, ar, as, v, at, w, x, au, av, aw, k, ax, ay, y, az, z int32
	var A, aA, aB, l, aC, aD, B, aE, C, D, aF, aG, aH, aI, E, aJ int32
	var aK, aL, F, aM, aN, G, n, aO, aP, H, o, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY int32
	var c, I, J, aZ, a0, K, L, a1, a2, N, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, O, be, bf, P, Q, bg, bh, R, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, S, bt, bu, T, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, U, bG, bH, V, W, bI, bJ, X, Y int64
	var bK, bL, bM, bN, bO, p, bP, bQ, bR, q, bS, bT, bU, Z, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, aa, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var f, cC, cD, cE, ab, cF, cG, ac, cH, cI, ad, cJ, r, cK, s, ae float64
	var af, ag, ah, d float64
	ai = m.G0
	b = ai - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+1072)) < 131073 {
		goto h
	}
	Fn935(m, b+1072)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	c = 0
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
	f = float64(0)
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h|128 != 195 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = g + base.I32_trunc_sat_f64_u(cC)
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	switch base.I32_rotl(i+-7, int32(31)) {
	case 0:
		goto r
	case 1:
		goto i
	case 2:
		goto e
	default:
		d = f
	case 5:
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 3120
	return
a:
	return
j:
	Fn2532(m, 42, 68376)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = float64(1)
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	Fn1711(m, b+976, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aa+-1) {
		goto s
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto d
	}
m:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	Fn188(m, b+960, l1, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB
	Fn1718(m, b+864, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto k
t:
	bP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	Fn2643(m, b+864, b+432, 85016, 1179944)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bR
	cK = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cK
	H = g + l1
	s = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = s
	o = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))))
	q = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	if o == 0 {
		goto j
	}
	if o != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto j
	}
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	Fn1711(m, b+992, b+416, b+400)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(Z+-1) {
		goto v
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+992))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto f
	}
n:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	Fn188(m, b+976, l1, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	Fn1718(m, b+864, b+272, b+256, b+240)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto k
c:
	if h != 195 {
		goto w
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	F = aK
x:
	if F != 103 {
		d = f
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = X
	Y = 4681224081570267136
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Y
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	aM = Fn2625(m, b+224, b+208)
	a = m.M
	if aM == 0 {
		d = f
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	Fn2643(m, b+864, b+192, 85016, 1180016)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bO
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cJ
	G = g + l1
	r = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = r
	n = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[10]))))
	p = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = p
	if n == 0 {
		goto y
	}
	if n != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto l
	}
y:
	Fn2532(m, 42, 68376)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 195 {
		goto z
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	E = aH
A:
	if E != 112 {
		goto B
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	W = 4680899725640073216
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	aJ = Fn2625(m, b+464, b+448)
	a = m.M
	if aJ != 0 {
		goto t
	}
B:
	if i != 17 {
		d = f
		goto b
	}
	goto c
g:
	switch i + -11 {
	case 0:
		goto e
	default:
		d = f
		goto b
	case 6:
		goto c
	}
C:
	l = g + l1
	cH = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cH
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bF
	Fn188(m, b+1024, l1, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = cI
	U = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = uint8(U)
	ad = float64(1)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		d = ad
		goto b
	}
	aD = 0
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if B == aD {
		goto o
	}
	if uint32(l1) < uint32(B) {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, _consts[14]))
	C = int32(uint32(l1) >> 5)
	D = aE + C&134217472 + C&224
	bG = *(*int64)(unsafe.Add(a, uint32(D)))
	bH = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bH^-1) == 0 {
		goto o
	}
D:
	aF = *(*int32)(unsafe.Add(a, _consts[15]))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(l1)>>9)))) = uint8(aG)
o:
	d = ad
	goto b
E:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	Q = 4680922815384256512
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Q
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	aw = Fn2625(m, b+592, b+576)
	a = m.M
	if aw == 0 {
		goto g
	}
	k = g + l1
	cF = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cF
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	Fn188(m, b+1024, l1, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = cG
	S = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = uint8(S)
	ac = float64(1)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		d = ac
		goto b
	}
	ay = 0
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if y == ay {
		goto p
	}
	if uint32(l1) < uint32(y) {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, _consts[14]))
	z = int32(uint32(l1) >> 5)
	A = az + z&134217472 + z&224
	bt = *(*int64)(unsafe.Add(a, uint32(A)))
	bu = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bu^-1) == 0 {
		goto p
	}
F:
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l1)>>9)))) = uint8(aB)
p:
	d = ac
	goto b
G:
	j = g + l1
	cD = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cD
	N = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	Fn188(m, b+1024, l1, b+816, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = cE
	O = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = uint8(O)
	ab = float64(1)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		d = ab
		goto b
	}
	as = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	if v == as {
		goto q
	}
	if uint32(l1) < uint32(v) {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	w = int32(uint32(l1) >> 5)
	x = at + w&134217472 + w&224
	be = *(*int64)(unsafe.Add(a, uint32(x)))
	bf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if be&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bf^-1) == 0 {
		goto q
	}
H:
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(l1)>>9)))) = uint8(av)
q:
	d = ab
	goto b
i:
	if h != 195 {
		goto I
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	u = ao
J:
	switch u&65535 + -100 {
	case 0:
		goto E
	default:
		goto g
	case 9:
		goto K
	}
r:
	if h != 195 {
		goto L
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	t = al
M:
	if t != 102 {
		goto N
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	J = 4680914019291234304
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = J
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	an = Fn2625(m, b+848, b+832)
	a = m.M
	if an != 0 {
		goto G
	}
N:
	switch i + -9 {
	case 0:
		goto i
	default:
		d = f
		goto b
	case 2:
		goto e
	case 8:
		goto c
	}
L:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	t = am
	goto M
I:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	u = ap
	goto J
K:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	L = 4680925014407512064
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	aq = Fn2625(m, b+720, b+704)
	a = m.M
	if aq != 0 {
		goto C
	}
	goto g
z:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	E = aI
	goto A
w:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	F = aL
	goto x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
	goto n
v:
	if Z == 0 {
		goto f
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	aR = Fn2518(m, b+384)
	a = m.M
	if aR != 0 {
		goto n
	}
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 0
	goto m
s:
	if aa == 0 {
		goto d
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	aV = Fn2518(m, b+144)
	a = m.M
	if aV != 0 {
		goto m
	}
	goto d
	goto d
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ds, b, dt, du, aJ, E, dv, dw, ah, F, dx, c, bC, bD, dy, aK int32
	var ai, G, dz, d, bE, bF, dA, aL, aj, H, dB, e, bG, bH, dC, aM int32
	var ak, I, dD, f, bI, bJ, dE, aN, al, J, dF, g, bK, bL, dG, aO int32
	var am, K, dH, h, bM, bN, dI, aP, an, L, dJ, i, bO, bP, dK, aQ int32
	var ao, N, dL, j, bQ, bR, dM, aR, ap, O, dN, k, bS, bT, dO, aS int32
	var aq, P, dP, l, bU, bV, dQ, aT, ar, Q, dR, n, bW, bX, dS, aU int32
	var as, R, dT, o, bY, bZ, dU, aV, at, S, dV, p, b0, b1, dW, aW int32
	var au, T, dX, q, b2, b3, dY, aX, av, U, dZ, r, b4, b5, d0, aY int32
	var aw, V, d1, s, b6, b7, d2, aZ, ax, W, d3, t, b8, b9, d4, a0 int32
	var ay, X, d5, u, ca, cb, d6, a1, az, Y, d7, v, cc, cd, d8, a2 int32
	var aA, Z, d9, w, ce, cf, ea, a3, aB, aa, eb, x, cg, ch, ec, a4 int32
	var aC, ab, ed, y, ci, cj, ee, a5, aD, ac, ef, z, ck, cl, eg, a6 int32
	var aE, ad, eh, A, cm, cn, ei, a7, aF, ae, ej, B, co, cp, ek, a8 int32
	var aG, af, el, C, cq, cr, em, a9, aH, cs, ag, en, D, ct, cu, eo int32
	var ba, ep, eq int32
	var aI, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF float64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV float64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb float64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr float64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH float64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX float64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc float64
	var cv, bb, cw, gd, ge, cx, gf, gg, gh, gi, gj, bc, cy, gk, gl, cz int64
	var gm, gn, gp, gq, gr, bd, cA, gs, gt, cB, gu, gv, gw, gx, gy, be int64
	var cC, gz, gA, cD, gB, gC, gD, gE, gF, bf, cE, gG, gH, cF, gI, gJ int64
	var gK, gL, gM, bg, cG, gN, gO, cH, gP, gQ, gR, gS, gT, bh, cI, gU int64
	var gV, cJ, gW, gX, gY, gZ, g0, bi, cK, g1, g2, cL, g3, g4, g5, g6 int64
	var g7, bj, cM, g8, g9, cN, ha, hb, hc, hd, he, bk, cO, hf, hg, cP int64
	var hh, hi, hj, hk, hl, bl, cQ, hm, hn, cR, ho, hp, hq, hr, hs, bm int64
	var cS, ht, hu, cT, hv, hw, hx, hy, hz, bn, cU, hA, hB, cV, hC, hD int64
	var hE, hF, hG, bo, cW, hH, hI, cX, hJ, hK, hL, hM, hN, bp, cY, hO int64
	var hP, cZ, hQ, hR, hS, hT, hU, bq, c0, hV, hW, c1, hX, hY, hZ, h0 int64
	var h1, br, c2, h2, h3, c3, h4, h5, h6, h7, h8, bs, c4, h9, ia, c5 int64
	var ib, ic, id, ie, ig, bt, c6, ih, ii, c7, ij, ik, il, im, in, bu int64
	var c8, io, ip, c9, iq, ir, is, it, iu, bv, da, iv, iw, db, ix, iy int64
	var iz, iA, iB, bw, dc, iC, iD, dd, iE, iF, iG, iH, iI, bx, de, iJ int64
	var iK, df, iL, iM, iN, iO, iP, by, dg, iQ, iR, dh, iS, iT, iU, iV int64
	var iW, bz, di, iX, iY, dj, iZ, i0, i1, i2, i3, bA, dk, i4, i5, dl int64
	var i6, i7, i8, i9, ja, bB, dm, jb, jc, dn, jd, je, jf, jg, jh, ji int64
	var do, dp, jj, jk, jl, dq, dr, jm, jn int64
	_, _ = dv, dw
	ds = m.G0
	b = ds - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto I
	}
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dt-(b+1392)) < 131073 {
		goto I
	}
	Fn935(m, b+1392)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto f
	}
I:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cv != 1 {
		goto J
	}
	if base.F64_eq(aI, float64(1)) != 0 {
		goto b
	}
	if base.F64_eq(aI, float64(2)) != 0 {
		goto b
	}
	if base.F64_eq(aI, float64(4)) != 0 {
		goto b
	}
	if base.F64_ne(aI, float64(8)) != 0 {
		goto g
	}
b:
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jl != 1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(gc, float64(250))
c:
	m.G0 = b + 3440
	return
f:
	return
g:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bb
	cw = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cw
	gd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bb
	ah = b + 912
	F = b + 896
	dx = m.G0
	c = dx - 32
	m.G0 = c
	cx = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if cx != bb {
		goto L
	}
	gf = *(*int64)(unsafe.Add(a, uint32(F)+8))
	er = *(*float64)(unsafe.Add(a, uint32(ah)))
	es = *(*float64)(unsafe.Add(a, uint32(F)))
	aK = base.B2i32(gf == 1) & base.F64_eq(er, es)
h:
	m.G0 = c + 32
	if aK != 0 {
		goto b
	}
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bc
	cy = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cy
	gk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bc
	ai = b + 880
	G = b + 864
	dz = m.G0
	d = dz - 32
	m.G0 = d
	cz = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if cz != bc {
		goto M
	}
	gm = *(*int64)(unsafe.Add(a, uint32(G)+8))
	ev = *(*float64)(unsafe.Add(a, uint32(ai)))
	ew = *(*float64)(unsafe.Add(a, uint32(G)))
	aL = base.B2i32(gm == 1) & base.F64_eq(ev, ew)
i:
	m.G0 = d + 32
	if aL != 0 {
		goto a
	}
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bd
	cA = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cA
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	aj = b + 848
	H = b + 832
	dB = m.G0
	e = dB - 32
	m.G0 = e
	cB = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if cB != bd {
		goto N
	}
	gu = *(*int64)(unsafe.Add(a, uint32(H)+8))
	ez = *(*float64)(unsafe.Add(a, uint32(aj)))
	eA = *(*float64)(unsafe.Add(a, uint32(H)))
	aM = base.B2i32(gu == 1) & base.F64_eq(ez, eA)
j:
	m.G0 = e + 32
	if aM != 0 {
		goto a
	}
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = be
	cC = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cC
	gz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = be
	ak = b + 816
	I = b + 800
	dD = m.G0
	f = dD - 32
	m.G0 = f
	cD = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if cD != be {
		goto O
	}
	gB = *(*int64)(unsafe.Add(a, uint32(I)+8))
	eD = *(*float64)(unsafe.Add(a, uint32(ak)))
	eE = *(*float64)(unsafe.Add(a, uint32(I)))
	aN = base.B2i32(gB == 1) & base.F64_eq(eD, eE)
k:
	m.G0 = f + 32
	if aN != 0 {
		goto a
	}
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bf
	cE = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cE
	gG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	al = b + 784
	J = b + 768
	dF = m.G0
	g = dF - 32
	m.G0 = g
	cF = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if cF != bf {
		goto P
	}
	gI = *(*int64)(unsafe.Add(a, uint32(J)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(al)))
	eI = *(*float64)(unsafe.Add(a, uint32(J)))
	aO = base.B2i32(gI == 1) & base.F64_eq(eH, eI)
l:
	m.G0 = g + 32
	if aO != 0 {
		goto a
	}
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	cG = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cG
	gN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bg
	am = b + 752
	K = b + 736
	dH = m.G0
	h = dH - 32
	m.G0 = h
	cH = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if cH != bg {
		goto Q
	}
	gP = *(*int64)(unsafe.Add(a, uint32(K)+8))
	eL = *(*float64)(unsafe.Add(a, uint32(am)))
	eM = *(*float64)(unsafe.Add(a, uint32(K)))
	aP = base.B2i32(gP == 1) & base.F64_eq(eL, eM)
m:
	m.G0 = h + 32
	if aP != 0 {
		goto a
	}
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bh
	cI = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	gU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bh
	an = b + 720
	L = b + 704
	dJ = m.G0
	i = dJ - 32
	m.G0 = i
	cJ = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if cJ != bh {
		goto R
	}
	gW = *(*int64)(unsafe.Add(a, uint32(L)+8))
	eP = *(*float64)(unsafe.Add(a, uint32(an)))
	eQ = *(*float64)(unsafe.Add(a, uint32(L)))
	aQ = base.B2i32(gW == 1) & base.F64_eq(eP, eQ)
n:
	m.G0 = i + 32
	if aQ != 0 {
		goto a
	}
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bi
	cK = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cK
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bi
	ao = b + 688
	N = b + 672
	dL = m.G0
	j = dL - 32
	m.G0 = j
	cL = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if cL != bi {
		goto S
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	eT = *(*float64)(unsafe.Add(a, uint32(ao)))
	eU = *(*float64)(unsafe.Add(a, uint32(N)))
	aR = base.B2i32(g3 == 1) & base.F64_eq(eT, eU)
o:
	m.G0 = j + 32
	if aR != 0 {
		goto a
	}
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bj
	cM = 4661225614328463360
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cM
	g8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	ap = b + 656
	O = b + 640
	dN = m.G0
	k = dN - 32
	m.G0 = k
	cN = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if cN != bj {
		goto T
	}
	ha = *(*int64)(unsafe.Add(a, uint32(O)+8))
	eX = *(*float64)(unsafe.Add(a, uint32(ap)))
	eY = *(*float64)(unsafe.Add(a, uint32(O)))
	aS = base.B2i32(ha == 1) & base.F64_eq(eX, eY)
p:
	m.G0 = k + 32
	if aS != 0 {
		goto a
	}
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bk
	cO = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cO
	hf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	aq = b + 624
	P = b + 608
	dP = m.G0
	l = dP - 32
	m.G0 = l
	cP = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if cP != bk {
		goto U
	}
	hh = *(*int64)(unsafe.Add(a, uint32(P)+8))
	e1 = *(*float64)(unsafe.Add(a, uint32(aq)))
	e2 = *(*float64)(unsafe.Add(a, uint32(P)))
	aT = base.B2i32(hh == 1) & base.F64_eq(e1, e2)
q:
	m.G0 = l + 32
	if aT != 0 {
		goto a
	}
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bl
	cQ = 4670232813583204352
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cQ
	hm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	ar = b + 592
	Q = b + 576
	dR = m.G0
	n = dR - 32
	m.G0 = n
	cR = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if cR != bl {
		goto V
	}
	ho = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	e5 = *(*float64)(unsafe.Add(a, uint32(ar)))
	e6 = *(*float64)(unsafe.Add(a, uint32(Q)))
	aU = base.B2i32(ho == 1) & base.F64_eq(e5, e6)
r:
	m.G0 = n + 32
	if aU != 0 {
		goto a
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bm
	cS = 4674736413210574848
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cS
	ht = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	as = b + 560
	R = b + 544
	dT = m.G0
	o = dT - 32
	m.G0 = o
	cT = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if cT != bm {
		goto W
	}
	hv = *(*int64)(unsafe.Add(a, uint32(R)+8))
	e9 = *(*float64)(unsafe.Add(a, uint32(as)))
	fa = *(*float64)(unsafe.Add(a, uint32(R)))
	aV = base.B2i32(hv == 1) & base.F64_eq(e9, fa)
s:
	m.G0 = o + 32
	if aV != 0 {
		goto a
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bn
	cU = 4679240012837945344
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cU
	hA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	at = b + 528
	S = b + 512
	dV = m.G0
	p = dV - 32
	m.G0 = p
	cV = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if cV != bn {
		goto X
	}
	hC = *(*int64)(unsafe.Add(a, uint32(S)+8))
	fd = *(*float64)(unsafe.Add(a, uint32(at)))
	fe = *(*float64)(unsafe.Add(a, uint32(S)))
	aW = base.B2i32(hC == 1) & base.F64_eq(fd, fe)
t:
	m.G0 = p + 32
	if aW != 0 {
		goto a
	}
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bo
	cW = 4683743612465315840
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
	hH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	au = b + 496
	T = b + 480
	dX = m.G0
	q = dX - 32
	m.G0 = q
	cX = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if cX != bo {
		goto Y
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(T)+8))
	fh = *(*float64)(unsafe.Add(a, uint32(au)))
	fi = *(*float64)(unsafe.Add(a, uint32(T)))
	aX = base.B2i32(hJ == 1) & base.F64_eq(fh, fi)
u:
	m.G0 = q + 32
	if aX != 0 {
		goto a
	}
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bp
	cY = 4688247212092686336
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	hO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	av = b + 464
	U = b + 448
	dZ = m.G0
	r = dZ - 32
	m.G0 = r
	cZ = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if cZ != bp {
		goto Z
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(U)+8))
	fl = *(*float64)(unsafe.Add(a, uint32(av)))
	fm = *(*float64)(unsafe.Add(a, uint32(U)))
	aY = base.B2i32(hQ == 1) & base.F64_eq(fl, fm)
v:
	m.G0 = r + 32
	if aY != 0 {
		goto a
	}
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	c0 = 4692750811720056832
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c0
	hV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	aw = b + 432
	V = b + 416
	d1 = m.G0
	s = d1 - 32
	m.G0 = s
	c1 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if c1 != bq {
		goto aa
	}
	hX = *(*int64)(unsafe.Add(a, uint32(V)+8))
	fp = *(*float64)(unsafe.Add(a, uint32(aw)))
	fq = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.B2i32(hX == 1) & base.F64_eq(fp, fq)
w:
	m.G0 = s + 32
	if aZ != 0 {
		goto a
	}
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = br
	c2 = 4697254411347427328
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c2
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	ax = b + 400
	W = b + 384
	d3 = m.G0
	t = d3 - 32
	m.G0 = t
	c3 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if c3 != br {
		goto ab
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	ft = *(*float64)(unsafe.Add(a, uint32(ax)))
	fu = *(*float64)(unsafe.Add(a, uint32(W)))
	a0 = base.B2i32(h4 == 1) & base.F64_eq(ft, fu)
x:
	m.G0 = t + 32
	if a0 != 0 {
		goto a
	}
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bs
	c4 = 4701758010974797824
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c4
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	ay = b + 368
	X = b + 352
	d5 = m.G0
	u = d5 - 32
	m.G0 = u
	c5 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if c5 != bs {
		goto ac
	}
	ib = *(*int64)(unsafe.Add(a, uint32(X)+8))
	fx = *(*float64)(unsafe.Add(a, uint32(ay)))
	fy = *(*float64)(unsafe.Add(a, uint32(X)))
	a1 = base.B2i32(ib == 1) & base.F64_eq(fx, fy)
y:
	m.G0 = u + 32
	if a1 != 0 {
		goto a
	}
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bt
	c6 = 4706261610602168320
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c6
	ih = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	az = b + 304
	Y = b + 288
	d7 = m.G0
	v = d7 - 32
	m.G0 = v
	c7 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if c7 != bt {
		goto ad
	}
	ij = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	fB = *(*float64)(unsafe.Add(a, uint32(az)))
	fC = *(*float64)(unsafe.Add(a, uint32(Y)))
	a2 = base.B2i32(ij == 1) & base.F64_eq(fB, fC)
z:
	m.G0 = v + 32
	if a2 != 0 {
		goto d
	}
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bu
	c8 = 4710765210229538816
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c8
	io = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	aA = b + 272
	Z = b + 256
	d9 = m.G0
	w = d9 - 32
	m.G0 = w
	c9 = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if c9 != bu {
		goto ae
	}
	iq = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	fF = *(*float64)(unsafe.Add(a, uint32(aA)))
	fG = *(*float64)(unsafe.Add(a, uint32(Z)))
	a3 = base.B2i32(iq == 1) & base.F64_eq(fF, fG)
A:
	m.G0 = w + 32
	if a3 != 0 {
		goto d
	}
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	da = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = da
	iv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	aB = b + 240
	aa = b + 224
	eb = m.G0
	x = eb - 32
	m.G0 = x
	db = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if db != bv {
		goto af
	}
	ix = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	fJ = *(*float64)(unsafe.Add(a, uint32(aB)))
	fK = *(*float64)(unsafe.Add(a, uint32(aa)))
	a4 = base.B2i32(ix == 1) & base.F64_eq(fJ, fK)
B:
	m.G0 = x + 32
	if a4 != 0 {
		goto d
	}
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bw
	dc = 4719772409484279808
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	iC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	aC = b + 208
	ab = b + 192
	ed = m.G0
	y = ed - 32
	m.G0 = y
	dd = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if dd != bw {
		goto ag
	}
	iE = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	fN = *(*float64)(unsafe.Add(a, uint32(aC)))
	fO = *(*float64)(unsafe.Add(a, uint32(ab)))
	a5 = base.B2i32(iE == 1) & base.F64_eq(fN, fO)
C:
	m.G0 = y + 32
	if a5 != 0 {
		goto d
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bx
	de = 4724276009111650304
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = de
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	aD = b + 176
	ac = b + 160
	ef = m.G0
	z = ef - 32
	m.G0 = z
	df = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if df != bx {
		goto ah
	}
	iL = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	fR = *(*float64)(unsafe.Add(a, uint32(aD)))
	fS = *(*float64)(unsafe.Add(a, uint32(ac)))
	a6 = base.B2i32(iL == 1) & base.F64_eq(fR, fS)
D:
	m.G0 = z + 32
	if a6 != 0 {
		goto e
	}
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = by
	dg = 4728779608739020800
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dg
	iQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	aE = b + 144
	ad = b + 128
	eh = m.G0
	A = eh - 32
	m.G0 = A
	dh = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	if dh != by {
		goto ai
	}
	iS = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	fV = *(*float64)(unsafe.Add(a, uint32(aE)))
	fW = *(*float64)(unsafe.Add(a, uint32(ad)))
	a7 = base.B2i32(iS == 1) & base.F64_eq(fV, fW)
E:
	m.G0 = A + 32
	if a7 != 0 {
		goto e
	}
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	di = 4733283208366391296
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = di
	iX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	aF = b + 112
	ae = b + 96
	ej = m.G0
	B = ej - 32
	m.G0 = B
	dj = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if dj != bz {
		goto aj
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	fZ = *(*float64)(unsafe.Add(a, uint32(aF)))
	f0 = *(*float64)(unsafe.Add(a, uint32(ae)))
	a8 = base.B2i32(iZ == 1) & base.F64_eq(fZ, f0)
F:
	m.G0 = B + 32
	if a8 != 0 {
		goto e
	}
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bA
	dk = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dk
	i4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	aG = b + 80
	af = b + 64
	el = m.G0
	C = el - 32
	m.G0 = C
	dl = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if dl != bA {
		goto ak
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	f3 = *(*float64)(unsafe.Add(a, uint32(aG)))
	f4 = *(*float64)(unsafe.Add(a, uint32(af)))
	a9 = base.B2i32(i6 == 1) & base.F64_eq(f3, f4)
G:
	m.G0 = C + 32
	if a9 != 0 {
		goto e
	}
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bB
	dm = 4742290407621132288
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dm
	jb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	aH = b + 48
	cs = 32
	ag = b + cs
	en = m.G0
	D = en - cs
	m.G0 = D
	dn = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if dn != bB {
		goto al
	}
	jd = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	f7 = *(*float64)(unsafe.Add(a, uint32(aH)))
	f8 = *(*float64)(unsafe.Add(a, uint32(ag)))
	ba = base.B2i32(jd == 1) & base.F64_eq(f7, f8)
H:
	m.G0 = D + 32
	if ba == 0 {
		goto am
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
J:
	aJ = base.I32_trunc_sat_f64_u(aI)
	E = base.I32_wrap_i64(cv)
	dv = base.B2i32(E != 1)
	if E != 1 {
		goto an
	}
	if aJ == 1 {
		goto b
	}
an:
	if E != 1 {
		goto ao
	}
	if aJ == 2 {
		goto b
	}
ao:
	dw = base.B2i32(E != 1)
	if E != 1 {
		goto ap
	}
	if aJ == 4 {
		goto b
	}
ap:
	if E != 1 {
		goto g
	}
	if aJ == 8 {
		goto b
	}
	goto g
L:
	bC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bD = base.I32_wrap_i64(cx)
	if bD&-129 != 67 {
		goto aq
	}
	if bC&-129 == 67 {
		gg = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = gg
		gh = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = gh
		gi = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(c))) = gi
		gj = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = gj
		dy = Fn2625(m, c+16, c)
		a = m.M
		aK = dy
		goto h
	}
aq:
	if bD != bC {
		aK = 0
		goto h
	}
	et = *(*float64)(unsafe.Add(a, uint32(ah)))
	eu = *(*float64)(unsafe.Add(a, uint32(F)))
	aK = base.B2i32(base.I32_trunc_sat_f64_u(et) == base.I32_trunc_sat_f64_u(eu))
	goto h
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto c
a:
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ji != 1 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	gb = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(gb, float64(5000))
	goto c
M:
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bF = base.I32_wrap_i64(cz)
	if bF&-129 != 67 {
		goto as
	}
	if bE&-129 == 67 {
		gn = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = gn
		gp = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = gp
		gq = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(d))) = gq
		gr = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = gr
		dA = Fn2625(m, d+16, d)
		a = m.M
		aL = dA
		goto i
	}
as:
	if bF != bE {
		aL = 0
		goto i
	}
	ex = *(*float64)(unsafe.Add(a, uint32(ai)))
	ey = *(*float64)(unsafe.Add(a, uint32(G)))
	aL = base.B2i32(base.I32_trunc_sat_f64_u(ex) == base.I32_trunc_sat_f64_u(ey))
	goto i
N:
	bG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bH = base.I32_wrap_i64(cB)
	if bH&-129 != 67 {
		goto at
	}
	if bG&-129 == 67 {
		gv = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = gv
		gw = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gw
		gx = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(e))) = gx
		gy = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = gy
		dC = Fn2625(m, e+16, e)
		a = m.M
		aM = dC
		goto j
	}
at:
	if bH != bG {
		aM = 0
		goto j
	}
	eB = *(*float64)(unsafe.Add(a, uint32(aj)))
	eC = *(*float64)(unsafe.Add(a, uint32(H)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(eB) == base.I32_trunc_sat_f64_u(eC))
	goto j
O:
	bI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bJ = base.I32_wrap_i64(cD)
	if bJ&-129 != 67 {
		goto au
	}
	if bI&-129 == 67 {
		gC = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = gC
		gD = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = gD
		gE = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(f))) = gE
		gF = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = gF
		dE = Fn2625(m, f+16, f)
		a = m.M
		aN = dE
		goto k
	}
au:
	if bJ != bI {
		aN = 0
		goto k
	}
	eF = *(*float64)(unsafe.Add(a, uint32(ak)))
	eG = *(*float64)(unsafe.Add(a, uint32(I)))
	aN = base.B2i32(base.I32_trunc_sat_f64_u(eF) == base.I32_trunc_sat_f64_u(eG))
	goto k
P:
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bL = base.I32_wrap_i64(cF)
	if bL&-129 != 67 {
		goto av
	}
	if bK&-129 == 67 {
		gJ = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = gJ
		gK = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = gK
		gL = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(g))) = gL
		gM = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = gM
		dG = Fn2625(m, g+16, g)
		a = m.M
		aO = dG
		goto l
	}
av:
	if bL != bK {
		aO = 0
		goto l
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(al)))
	eK = *(*float64)(unsafe.Add(a, uint32(J)))
	aO = base.B2i32(base.I32_trunc_sat_f64_u(eJ) == base.I32_trunc_sat_f64_u(eK))
	goto l
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bN = base.I32_wrap_i64(cH)
	if bN&-129 != 67 {
		goto aw
	}
	if bM&-129 == 67 {
		gQ = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = gQ
		gR = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = gR
		gS = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(h))) = gS
		gT = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = gT
		dI = Fn2625(m, h+16, h)
		a = m.M
		aP = dI
		goto m
	}
aw:
	if bN != bM {
		aP = 0
		goto m
	}
	eN = *(*float64)(unsafe.Add(a, uint32(am)))
	eO = *(*float64)(unsafe.Add(a, uint32(K)))
	aP = base.B2i32(base.I32_trunc_sat_f64_u(eN) == base.I32_trunc_sat_f64_u(eO))
	goto m
R:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bP = base.I32_wrap_i64(cJ)
	if bP&-129 != 67 {
		goto ax
	}
	if bO&-129 == 67 {
		gX = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = gX
		gY = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = gY
		gZ = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(i))) = gZ
		g0 = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = g0
		dK = Fn2625(m, i+16, i)
		a = m.M
		aQ = dK
		goto n
	}
ax:
	if bP != bO {
		aQ = 0
		goto n
	}
	eR = *(*float64)(unsafe.Add(a, uint32(an)))
	eS = *(*float64)(unsafe.Add(a, uint32(L)))
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(eR) == base.I32_trunc_sat_f64_u(eS))
	goto n
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bR = base.I32_wrap_i64(cL)
	if bR&-129 != 67 {
		goto ay
	}
	if bQ&-129 == 67 {
		g4 = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = g4
		g5 = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = g5
		g6 = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(j))) = g6
		g7 = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = g7
		dM = Fn2625(m, j+16, j)
		a = m.M
		aR = dM
		goto o
	}
ay:
	if bR != bQ {
		aR = 0
		goto o
	}
	eV = *(*float64)(unsafe.Add(a, uint32(ao)))
	eW = *(*float64)(unsafe.Add(a, uint32(N)))
	aR = base.B2i32(base.I32_trunc_sat_f64_u(eV) == base.I32_trunc_sat_f64_u(eW))
	goto o
T:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bT = base.I32_wrap_i64(cN)
	if bT&-129 != 67 {
		goto az
	}
	if bS&-129 == 67 {
		hb = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = hb
		hc = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(k))) = hd
		he = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = he
		dO = Fn2625(m, k+16, k)
		a = m.M
		aS = dO
		goto p
	}
az:
	if bT != bS {
		aS = 0
		goto p
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(ap)))
	e0 = *(*float64)(unsafe.Add(a, uint32(O)))
	aS = base.B2i32(base.I32_trunc_sat_f64_u(eZ) == base.I32_trunc_sat_f64_u(e0))
	goto p
U:
	bU = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bV = base.I32_wrap_i64(cP)
	if bV&-129 != 67 {
		goto aA
	}
	if bU&-129 == 67 {
		hi = *(*int64)(unsafe.Add(a, uint32(aq)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(aq)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = hj
		hk = *(*int64)(unsafe.Add(a, uint32(P)))
		*(*int64)(unsafe.Add(a, uint32(l))) = hk
		hl = *(*int64)(unsafe.Add(a, uint32(P)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = hl
		dQ = Fn2625(m, l+16, l)
		a = m.M
		aT = dQ
		goto q
	}
aA:
	if bV != bU {
		aT = 0
		goto q
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(aq)))
	e4 = *(*float64)(unsafe.Add(a, uint32(P)))
	aT = base.B2i32(base.I32_trunc_sat_f64_u(e3) == base.I32_trunc_sat_f64_u(e4))
	goto q
V:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bX = base.I32_wrap_i64(cR)
	if bX&-129 != 67 {
		goto aB
	}
	if bW&-129 == 67 {
		hp = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = hp
		hq = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(n))) = hr
		hs = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = hs
		dS = Fn2625(m, n+16, n)
		a = m.M
		aU = dS
		goto r
	}
aB:
	if bX != bW {
		aU = 0
		goto r
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(ar)))
	e8 = *(*float64)(unsafe.Add(a, uint32(Q)))
	aU = base.B2i32(base.I32_trunc_sat_f64_u(e7) == base.I32_trunc_sat_f64_u(e8))
	goto r
W:
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bZ = base.I32_wrap_i64(cT)
	if bZ&-129 != 67 {
		goto aC
	}
	if bY&-129 == 67 {
		hw = *(*int64)(unsafe.Add(a, uint32(as)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = hw
		hx = *(*int64)(unsafe.Add(a, uint32(as)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = hx
		hy = *(*int64)(unsafe.Add(a, uint32(R)))
		*(*int64)(unsafe.Add(a, uint32(o))) = hy
		hz = *(*int64)(unsafe.Add(a, uint32(R)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = hz
		dU = Fn2625(m, o+16, o)
		a = m.M
		aV = dU
		goto s
	}
aC:
	if bZ != bY {
		aV = 0
		goto s
	}
	fb = *(*float64)(unsafe.Add(a, uint32(as)))
	fc = *(*float64)(unsafe.Add(a, uint32(R)))
	aV = base.B2i32(base.I32_trunc_sat_f64_u(fb) == base.I32_trunc_sat_f64_u(fc))
	goto s
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b1 = base.I32_wrap_i64(cV)
	if b1&-129 != 67 {
		goto aD
	}
	if b0&-129 == 67 {
		hD = *(*int64)(unsafe.Add(a, uint32(at)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = hD
		hE = *(*int64)(unsafe.Add(a, uint32(at)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = hE
		hF = *(*int64)(unsafe.Add(a, uint32(S)))
		*(*int64)(unsafe.Add(a, uint32(p))) = hF
		hG = *(*int64)(unsafe.Add(a, uint32(S)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = hG
		dW = Fn2625(m, p+16, p)
		a = m.M
		aW = dW
		goto t
	}
aD:
	if b1 != b0 {
		aW = 0
		goto t
	}
	ff = *(*float64)(unsafe.Add(a, uint32(at)))
	fg = *(*float64)(unsafe.Add(a, uint32(S)))
	aW = base.B2i32(base.I32_trunc_sat_f64_u(ff) == base.I32_trunc_sat_f64_u(fg))
	goto t
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = base.I32_wrap_i64(cX)
	if b3&-129 != 67 {
		goto aE
	}
	if b2&-129 == 67 {
		hK = *(*int64)(unsafe.Add(a, uint32(au)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = hK
		hL = *(*int64)(unsafe.Add(a, uint32(au)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = hL
		hM = *(*int64)(unsafe.Add(a, uint32(T)))
		*(*int64)(unsafe.Add(a, uint32(q))) = hM
		hN = *(*int64)(unsafe.Add(a, uint32(T)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = hN
		dY = Fn2625(m, q+16, q)
		a = m.M
		aX = dY
		goto u
	}
aE:
	if b3 != b2 {
		aX = 0
		goto u
	}
	fj = *(*float64)(unsafe.Add(a, uint32(au)))
	fk = *(*float64)(unsafe.Add(a, uint32(T)))
	aX = base.B2i32(base.I32_trunc_sat_f64_u(fj) == base.I32_trunc_sat_f64_u(fk))
	goto u
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b5 = base.I32_wrap_i64(cZ)
	if b5&-129 != 67 {
		goto aF
	}
	if b4&-129 == 67 {
		hR = *(*int64)(unsafe.Add(a, uint32(av)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = hR
		hS = *(*int64)(unsafe.Add(a, uint32(av)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = hS
		hT = *(*int64)(unsafe.Add(a, uint32(U)))
		*(*int64)(unsafe.Add(a, uint32(r))) = hT
		hU = *(*int64)(unsafe.Add(a, uint32(U)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = hU
		d0 = Fn2625(m, r+16, r)
		a = m.M
		aY = d0
		goto v
	}
aF:
	if b5 != b4 {
		aY = 0
		goto v
	}
	fn = *(*float64)(unsafe.Add(a, uint32(av)))
	fo = *(*float64)(unsafe.Add(a, uint32(U)))
	aY = base.B2i32(base.I32_trunc_sat_f64_u(fn) == base.I32_trunc_sat_f64_u(fo))
	goto v
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b7 = base.I32_wrap_i64(c1)
	if b7&-129 != 67 {
		goto aG
	}
	if b6&-129 == 67 {
		hY = *(*int64)(unsafe.Add(a, uint32(aw)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = hY
		hZ = *(*int64)(unsafe.Add(a, uint32(aw)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = hZ
		h0 = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(s))) = h0
		h1 = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = h1
		d2 = Fn2625(m, s+16, s)
		a = m.M
		aZ = d2
		goto w
	}
aG:
	if b7 != b6 {
		aZ = 0
		goto w
	}
	fr = *(*float64)(unsafe.Add(a, uint32(aw)))
	fs = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.B2i32(base.I32_trunc_sat_f64_u(fr) == base.I32_trunc_sat_f64_u(fs))
	goto w
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b9 = base.I32_wrap_i64(c3)
	if b9&-129 != 67 {
		goto aH
	}
	if b8&-129 == 67 {
		h5 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+24)) = h5
		h6 = *(*int64)(unsafe.Add(a, uint32(ax)))
		*(*int64)(unsafe.Add(a, uint32(t)+16)) = h6
		h7 = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(t))) = h7
		h8 = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = h8
		d4 = Fn2625(m, t+16, t)
		a = m.M
		a0 = d4
		goto x
	}
aH:
	if b9 != b8 {
		a0 = 0
		goto x
	}
	fv = *(*float64)(unsafe.Add(a, uint32(ax)))
	fw = *(*float64)(unsafe.Add(a, uint32(W)))
	a0 = base.B2i32(base.I32_trunc_sat_f64_u(fv) == base.I32_trunc_sat_f64_u(fw))
	goto x
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cb = base.I32_wrap_i64(c5)
	if cb&-129 != 67 {
		goto aI
	}
	if ca&-129 == 67 {
		ic = *(*int64)(unsafe.Add(a, uint32(ay)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = ic
		id = *(*int64)(unsafe.Add(a, uint32(ay)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = id
		ie = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(u))) = ie
		ig = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = ig
		d6 = Fn2625(m, u+16, u)
		a = m.M
		a1 = d6
		goto y
	}
aI:
	if cb != ca {
		a1 = 0
		goto y
	}
	fz = *(*float64)(unsafe.Add(a, uint32(ay)))
	fA = *(*float64)(unsafe.Add(a, uint32(X)))
	a1 = base.B2i32(base.I32_trunc_sat_f64_u(fz) == base.I32_trunc_sat_f64_u(fA))
	goto y
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cd = base.I32_wrap_i64(c7)
	if cd&-129 != 67 {
		goto aJ
	}
	if cc&-129 == 67 {
		ik = *(*int64)(unsafe.Add(a, uint32(az)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = ik
		il = *(*int64)(unsafe.Add(a, uint32(az)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = il
		im = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(v))) = im
		in = *(*int64)(unsafe.Add(a, uint32(Y)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = in
		d8 = Fn2625(m, v+16, v)
		a = m.M
		a2 = d8
		goto z
	}
aJ:
	if cd != cc {
		a2 = 0
		goto z
	}
	fD = *(*float64)(unsafe.Add(a, uint32(az)))
	fE = *(*float64)(unsafe.Add(a, uint32(Y)))
	a2 = base.B2i32(base.I32_trunc_sat_f64_u(fD) == base.I32_trunc_sat_f64_u(fE))
	goto z
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cf = base.I32_wrap_i64(c9)
	if cf&-129 != 67 {
		goto aK
	}
	if ce&-129 == 67 {
		ir = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = ir
		is = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = is
		it = *(*int64)(unsafe.Add(a, uint32(Z)))
		*(*int64)(unsafe.Add(a, uint32(w))) = it
		iu = *(*int64)(unsafe.Add(a, uint32(Z)+8))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = iu
		ea = Fn2625(m, w+16, w)
		a = m.M
		a3 = ea
		goto A
	}
aK:
	if cf != ce {
		a3 = 0
		goto A
	}
	fH = *(*float64)(unsafe.Add(a, uint32(aA)))
	fI = *(*float64)(unsafe.Add(a, uint32(Z)))
	a3 = base.B2i32(base.I32_trunc_sat_f64_u(fH) == base.I32_trunc_sat_f64_u(fI))
	goto A
af:
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ch = base.I32_wrap_i64(db)
	if ch&-129 != 67 {
		goto aL
	}
	if cg&-129 == 67 {
		iy = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+24)) = iy
		iz = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(x)+16)) = iz
		iA = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(x))) = iA
		iB = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = iB
		ec = Fn2625(m, x+16, x)
		a = m.M
		a4 = ec
		goto B
	}
aL:
	if ch != cg {
		a4 = 0
		goto B
	}
	fL = *(*float64)(unsafe.Add(a, uint32(aB)))
	fM = *(*float64)(unsafe.Add(a, uint32(aa)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(fL) == base.I32_trunc_sat_f64_u(fM))
	goto B
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cj = base.I32_wrap_i64(dd)
	if cj&-129 != 67 {
		goto aM
	}
	if ci&-129 == 67 {
		iF = *(*int64)(unsafe.Add(a, uint32(aC)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = iF
		iG = *(*int64)(unsafe.Add(a, uint32(aC)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = iG
		iH = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(y))) = iH
		iI = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = iI
		ee = Fn2625(m, y+16, y)
		a = m.M
		a5 = ee
		goto C
	}
aM:
	if cj != ci {
		a5 = 0
		goto C
	}
	fP = *(*float64)(unsafe.Add(a, uint32(aC)))
	fQ = *(*float64)(unsafe.Add(a, uint32(ab)))
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(fP) == base.I32_trunc_sat_f64_u(fQ))
	goto C
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cl = base.I32_wrap_i64(df)
	if cl&-129 != 67 {
		goto aN
	}
	if ck&-129 == 67 {
		iM = *(*int64)(unsafe.Add(a, uint32(aD)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+24)) = iM
		iN = *(*int64)(unsafe.Add(a, uint32(aD)))
		*(*int64)(unsafe.Add(a, uint32(z)+16)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(z))) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = iP
		eg = Fn2625(m, z+16, z)
		a = m.M
		a6 = eg
		goto D
	}
aN:
	if cl != ck {
		a6 = 0
		goto D
	}
	fT = *(*float64)(unsafe.Add(a, uint32(aD)))
	fU = *(*float64)(unsafe.Add(a, uint32(ac)))
	a6 = base.B2i32(base.I32_trunc_sat_f64_u(fT) == base.I32_trunc_sat_f64_u(fU))
	goto D
ai:
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cn = base.I32_wrap_i64(dh)
	if cn&-129 != 67 {
		goto aO
	}
	if cm&-129 == 67 {
		iT = *(*int64)(unsafe.Add(a, uint32(aE)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = iT
		iU = *(*int64)(unsafe.Add(a, uint32(aE)))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = iU
		iV = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(A))) = iV
		iW = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = iW
		ei = Fn2625(m, A+16, A)
		a = m.M
		a7 = ei
		goto E
	}
aO:
	if cn != cm {
		a7 = 0
		goto E
	}
	fX = *(*float64)(unsafe.Add(a, uint32(aE)))
	fY = *(*float64)(unsafe.Add(a, uint32(ad)))
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(fX) == base.I32_trunc_sat_f64_u(fY))
	goto E
aj:
	co = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cp = base.I32_wrap_i64(dj)
	if cp&-129 != 67 {
		goto aP
	}
	if co&-129 == 67 {
		i0 = *(*int64)(unsafe.Add(a, uint32(aF)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = i0
		i1 = *(*int64)(unsafe.Add(a, uint32(aF)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = i1
		i2 = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(B))) = i2
		i3 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = i3
		ek = Fn2625(m, B+16, B)
		a = m.M
		a8 = ek
		goto F
	}
aP:
	if cp != co {
		a8 = 0
		goto F
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(aF)))
	f2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	a8 = base.B2i32(base.I32_trunc_sat_f64_u(f1) == base.I32_trunc_sat_f64_u(f2))
	goto F
ak:
	cq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cr = base.I32_wrap_i64(dl)
	if cr&-129 != 67 {
		goto aQ
	}
	if cq&-129 == 67 {
		i7 = *(*int64)(unsafe.Add(a, uint32(aG)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = i7
		i8 = *(*int64)(unsafe.Add(a, uint32(aG)))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = i8
		i9 = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(C))) = i9
		ja = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = ja
		em = Fn2625(m, C+16, C)
		a = m.M
		a9 = em
		goto G
	}
aQ:
	if cr != cq {
		a9 = 0
		goto G
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(aG)))
	f6 = *(*float64)(unsafe.Add(a, uint32(af)))
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(f5) == base.I32_trunc_sat_f64_u(f6))
	goto G
al:
	ct = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cu = base.I32_wrap_i64(dn)
	if cu&-129 != 67 {
		goto aR
	}
	if ct&-129 == 67 {
		je = *(*int64)(unsafe.Add(a, uint32(aH)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = je
		jf = *(*int64)(unsafe.Add(a, uint32(aH)))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = jf
		jg = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(D))) = jg
		jh = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = jh
		eo = Fn2625(m, D+16, D)
		a = m.M
		ba = eo
		goto H
	}
aR:
	if cu != ct {
		ba = 0
		goto H
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(aH)))
	ga = *(*float64)(unsafe.Add(a, uint32(ag)))
	ba = base.B2i32(base.I32_trunc_sat_f64_u(f9) == base.I32_trunc_sat_f64_u(ga))
	goto H
ar:
	do = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = do
	dp = 4662219572839972864
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dp
	jj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	Fn1532(m, l0, b+336, b+320)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto f
	}
	goto c
K:
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dq
	dr = 4643000109586448384
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dr
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jn
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn1532(m, l0, b+16, b)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, l, f, aA, aB, aC, aD, d, n, aE, aF int32
	var H, I, aG, aH, aI, aJ, aK, J, K, aL, L, aM, o, N, s, aN int32
	var aO, aP, i, g, aQ, e, O, P, aR, j, aS, aT, aU, Q, aV, R int32
	var S, aW, aX, aY, aZ, t, a0, T, h, a1, a2, U, a3, V, W, a4 int32
	var a5, a6, u, a7, a8, a9, ba, X, bb, Y, bc, Z, aa, bd, be, bf int32
	var c, bg, bh, bi, bj, bk, bl, bm, bn, v, bo, bp, bq, ab, br, bs int64
	var bt, bu, bv, bw, ac, ad, p, ae, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, w, ag, cb, cc, ah, cd, ce, cf, cg, ch, ci, cj, ai, ck, cl int64
	var q, cm, cn, x, co, cp, aj, y, cq, cr, cs, ct, ak, al, cu, cv int64
	var cw, am, cx, cy, an, ao, ap, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, z, cM, cN, cO, cP, aq int64
	var k, A, B, ar, cQ, cR, C, as, cS, cT, cU, cV, cW, D, r, at float64
	var E, F, G, cX, cY, cZ, au float64
	_, _ = aA, aB
	av = m.G0
	b = av - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+864)) < 131073 {
		goto i
	}
	Fn935(m, b+864)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
i:
	c = 0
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
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	Fn2643(m, b+816, b+656, 87824, 1400912)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bn
	Fn2643(m, b+2912, b+640, 87784, 1400984)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bo
	k = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if v != 1 {
		goto t
	}
	if base.F64_eq(k, float64(15)) != 0 {
		goto b
	}
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	if base.F64_eq(k, float64(11)) != 0 {
		goto j
	}
	if base.F64_eq(k, float64(5)) != 0 {
		goto k
	}
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	Fn76(m, b+2912, l1, b+448, b+432)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ak = 37
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	G = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = G
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	h = T + l1
	al = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2624)))
	cX = *(*float64)(unsafe.Add(a, uint32(h)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	cu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	Fn237(m, b+752, b+416, b+400)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = cY
	am = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))) = uint8(am)
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto d
	}
	a2 = 0
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	if U == a2 {
		goto d
	}
	if uint32(l1) < uint32(U) {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[14]))
	V = int32(uint32(l1) >> 5)
	W = a3 + V&134217472 + V&224
	cx = *(*int64)(unsafe.Add(a, uint32(W)))
	cy = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if cx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cy^-1) == 0 {
		goto d
	}
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(l1)>>9)))) = uint8(a5)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	an = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2624)))
	cZ = *(*float64)(unsafe.Add(a, uint32(h)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cZ
	cz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	cB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	Fn790(m, b+848, l1, b+384, b+368, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = T
l:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	Fn2643(m, b+2912, b+48, 87904, 1463480)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if a8 == 0 {
		goto v
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	Fn1562(m, b+784, b+32, 87976, b+16, 1463552, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+848))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	if z != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(au) != 0 {
		goto m
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	Fn254(m, b+816, l1, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
e:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 2928
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(t))) = y
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(o)
	if o == 0 {
		goto c
	}
	N = b + 760
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = A
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	C = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = base.I64_extend_i32_u(s) & 255
	if 1 < uint32((s+-1)&255) {
		goto w
	}
	as = float64(0)
	if base.F64_gt(C, as)|base.F64_lt(C, as) == 1 {
		goto n
	}
o:
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cp
	Fn239(m, b+2912, l1, b+464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = A
	aZ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+2048)) = uint8(aZ)
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(d)+2040)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aj
	y = 2
	t = N
	goto f
x:
	L = base.I32_wrap_i64(ab)
	if L&-129 != 67 {
		goto p
	}
	if n&127 != 67 {
		goto p
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	aM = Fn2625(m, b+608, b+592)
	a = m.M
	o = aM
	goto g
j:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	Fn2643(m, b+800, b+336, 87904, 1404512)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bJ
	Fn2643(m, b+768, b+320, 68448, 1404584)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	Fn2643(m, b+752, b+304, 69848, 1404656)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bP
	Fn2643(m, b+720, b+288, 68440, 1404728)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = J + l1
	cR = *(*float64)(unsafe.Add(a, uint32(K)+2584))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(K)+2592)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cR
	bR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	Fn789(m, b+848, l1, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	u = J
	goto l
b:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	Fn2643(m, b+800, b+176, 87904, 1404368)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn2643(m, b+768, b+160, 68448, 1404440)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = H + l1
	cQ = *(*float64)(unsafe.Add(a, uint32(I)+2584))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(I)+2592)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cQ
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	bD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	Fn789(m, b+848, l1, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	u = H
	goto l
k:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bq
	Fn244(m, b+2912, l1, b+624)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	d = aD + l1
	B = *(*float64)(unsafe.Add(a, uint32(d)+2008))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2016)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = B
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab != 1 {
		goto x
	}
	o = base.B2i32(n == 1) & base.F64_eq(ar, B)
	goto g
t:
	l = base.I32_trunc_sat_f64_u(k)
	f = base.I32_wrap_i64(v)
	aA = base.B2i32(f != 1)
	if f != 1 {
		goto y
	}
	if l == 15 {
		goto b
	}
y:
	if f != 1 {
		goto z
	}
	if l == 0 {
		goto b
	}
z:
	aB = base.B2i32(f != 1)
	if f != 1 {
		goto A
	}
	if l == 11 {
		goto j
	}
A:
	if f != 1 {
		goto c
	}
	if l != 5 {
		goto c
	}
	goto k
p:
	if L != n {
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = 0
		y = 2
		t = b + 792
		goto f
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(B))
	goto g
n:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b8
	Fn239(m, b+2912, l1, b+560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ca
	Fn2643(m, b+736, b+544, 87784, 1404800)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	ag = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = w
	cb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	i = b + 528
	g = b + 512
	aQ = m.G0
	e = aQ - 32
	m.G0 = e
	ah = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if ah != w {
		goto B
	}
	cd = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cS = *(*float64)(unsafe.Add(a, uint32(i)))
	cT = *(*float64)(unsafe.Add(a, uint32(g)))
	j = base.B2i32(cd == 1) & base.F64_eq(cS, cT)
h:
	m.G0 = e + 32
	if j != 0 {
		goto C
	}
	r = base.F64_convert_i32_s(j)
D:
	at = float64(0)
	if base.F64_gt(r, at)|base.F64_lt(r, at) == 1 {
		goto E
	}
	x = 2
	F = r
q:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = F
	y = x
	t = N
	goto f
w:
	if s&255 == 0 {
		goto o
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
	aN = Fn2518(m, b+576)
	a = m.M
	if aN == 0 {
		goto o
	}
	goto n
C:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	Fn2643(m, b+2912, b+496, 87856, 1404872)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if base.B2i32(ai == 0) == 0 {
		goto F
	}
	D = float64(0)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = D
	r = D
	goto D
B:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = base.I32_wrap_i64(ah)
	if P&-129 != 67 {
		goto H
	}
	if O&-129 == 67 {
		ce = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(e))) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ch
		aR = Fn2625(m, e+16, e)
		a = m.M
		j = aR
		goto h
	}
H:
	if P != O {
		j = 0
		goto h
	}
	cU = *(*float64)(unsafe.Add(a, uint32(i)))
	cV = *(*float64)(unsafe.Add(a, uint32(g)))
	j = base.B2i32(base.I32_trunc_sat_f64_u(cU) == base.I32_trunc_sat_f64_u(cV))
	goto h
F:
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	D = base.F64_convert_i32_u(base.B2i32(ai != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cW) != 0))
	goto G
E:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	Fn2643(m, b+2912, b+480, 87856, 1404944)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+2056)) = E
	if uint32(base.I32_wrap_i64(q)) < 3 {
		x = q
		F = E
		goto q
	}
	aU = 0
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	if Q == aU {
		goto r
	}
	if uint32(l1) < uint32(Q) {
		goto I
	}
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	R = int32(uint32(l1) >> 5)
	S = aV + R&134217472 + R&224
	cm = *(*int64)(unsafe.Add(a, uint32(S)))
	cn = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if cm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cn^-1) == 0 {
		goto r
	}
I:
	aW = *(*int32)(unsafe.Add(a, _consts[15]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(l1)>>9)))) = uint8(aX)
r:
	x = q
	F = E
	goto q
v:
	Fn2532(m, 42, 67560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(l1)
	X = u + l1
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[21]))) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[20]))) = au
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto e
	}
	bb = 0
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	if Y == bb {
		goto s
	}
	if uint32(l1) < uint32(Y) {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = int32(uint32(l1) >> 5)
	aa = bc + Z&134217472 + Z&224
	cO = *(*int64)(unsafe.Add(a, uint32(aa)))
	cP = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if cO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cP^-1) == 0 {
		goto s
	}
J:
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l1)>>9)))) = uint8(be)
s:
	goto e
	goto e
}
func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, ax, b, I, x, r, y, J, ay, az, aA, h, k, aB, s, o int32
	var K, aC, aD, aE, aF, L, N, aG, aH, O, z, A, p, P, aI, aJ int32
	var Q, aK, R, aL, S, T, e, g, c, B, C, l, aM, aN, d, U int32
	var D, aO, aP, aQ, V, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, W, X, E, Y, Z, bc int32
	var F, bd, be, bf, bg, bh int32
	var G, bi, i, H, aa, bj, f, bk, bl, ab, ac, ad, bm, bn, bo, bp float64
	var bq float64
	var n, ae, br, af, bs, bt, bu, bv, ag, ah, ai, bw, bx, aj, by, bz int64
	var ak, j, al, am, bA, bB, bC, bD, bE, an, bF, bG, bH, bI, bJ, bK int64
	var ao, ap, bL, bM, bN, bO, bP, bQ, aq, ar, bR, bS, as, at, t, au int64
	var bT, bU, bV, bW, bX, bY, u, bZ, b0, b1, v, b2, b3, w, av, b4 int64
	var b5, b6, b7, b8, b9, aw int64
	_, _, _, _, _ = aF, aH, aI, a3, a5
	q = 0
	ax = m.G0
	b = ax - 2864
	m.G0 = b
	I = -1
	x = q
	r = q
	y = q
	G = float64(0)
	J = q
m:
	if I == 1 {
		e = x
		g = r
		c = y
		f = G
		B = J
		goto g
	}
	if 33030144 <= uint32(b+768) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+768)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = G
	Fn935(m, b+768)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	h = aA + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bi = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = r
	k = b + 760
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	Fn2643(m, b+736, b+424, 107240, 1349216)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	H = *(*float64)(unsafe.Add(a, uint32(h)+120))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+2824)) = H
	o = b + 728
	aa = *(*float64)(unsafe.Add(a, uint32(b)+736))
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if af != 1 {
		goto n
	}
	if s != 1 {
		goto b
	}
	if base.F64_eq(aa, H) != 0 {
		goto e
	}
b:
	aF = 0
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	N = L + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = N
	aG = *(*int32)(unsafe.Add(a, _consts[23]))
	if L < aG {
		R = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = i
	aH = 0
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	if O <= z {
		P = z
		goto o
	}
	A = z
p:
	if A != 0 {
		goto q
	}
	p = 8
r:
	if p < O {
		A = p
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = p
	P = p
o:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = Fn931(m, aJ, P*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[24])) = Q
	if Q != 0 {
		goto s
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto u
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
v:
	m.G0 = b + 2864
	return
a:
	bb = int32(m.ExcTag)
	b7 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bb == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
g:
	if B != 0 {
		goto y
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = base.I32_wrap_i64(aj)
	if C != 33 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	l = b + 624
	aM = 0
	aN = m.G0
	d = aN - 48
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(b+344)))
	D = U + base.I32_trunc_sat_f64_u(bk)
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if aO == aM {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aP != 0 {
		goto B
	}
A:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
c:
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = am
	bA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bA
	V = base.I32_wrap_i64(am)
	if V == 33 {
		goto C
	}
	if V != 6 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
k:
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	aR = Fn2624(m, b+328, 7576, 6)
	a = m.M
	ab = base.F64_convert_i32_s(aR)
E:
	an = aj & 4294967295
	ac = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(ab, float64(0)) != 0 {
		goto d
	}
	if an != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto d
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	Fn2643(m, b+752, b+312, 320, 1349360)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	aT = Fn2624(m, b+296, 108232, 17)
	a = m.M
	if aT == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	Fn2643(m, b+608, b+280, 344, 1349432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aV = Fn2624(m, b+264, 108256, 72)
	a = m.M
	if aV != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	Fn2643(m, b+720, b+248, 344, 1349504)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	aX = Fn2624(m, b+232, 108336, 77)
	a = m.M
	if aX != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	Fn2643(m, b+592, b+216, 344, 1349576)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	aZ = Fn2624(m, b+200, 108424, 55)
	a = m.M
	if aZ != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	Fn2643(m, b+576, b+184, 344, 1349648)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	a1 = Fn2624(m, b+168, 108488, 47)
	a = m.M
	if a1 == 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	ad = float64(0)
G:
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(e))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = f
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	bm = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	Fn1713(m, b+544, b+152, b+136, b+120)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
H:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = a4 + -1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bY
	bn = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bn
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn1724(m, b+512, b+104, b+88)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(g))) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = f
	bo = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bo
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn1724(m, b+480, b+72, b+56)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = av
	bp = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn1724(m, b+448, b+40, b+24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if B == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = f
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	Fn2530(m, b+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ag
	bj = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bj
	if ag != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = i
	Fn2532(m, 42, 67560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
n:
	K = base.I32_wrap_i64(af)
	if K&-129 != 67 {
		goto L
	}
	if s&127 == 67 {
		goto M
	}
L:
	if K != s {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = i
	bs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	aC = Fn2625(m, b+408, b+392)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto e
K:
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2844)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = i
	bw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	Fn1562(m, b+656, b+376, 107240, b+360, 1349288, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
i:
	aL = *(*int32)(unsafe.Add(a, _consts[24]))
	S = aL + R*164 + -164
	T = b + 444
	if T == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	e = k
	g = o
	c = h
	f = i
	B = 0
	goto g
s:
	aK = *(*int32)(unsafe.Add(a, _consts[22]))
	R = aK
	goto i
q:
	p = A << 1
	goto r
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = a6 + -1
	bW = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bX
	goto J
z:
	ab = base.F64_convert_i32_u(base.B2i32(2 < uint32(C&-5)) & base.B2i32(C&-129 != 67))
	goto E
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(U+aQ)))
	if j == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = al
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = al
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		Fn2513(m, d+32, j)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto k
C:
	bB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	bl = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bl))
	goto k
d:
	if an != 7 {
		goto I
	}
	ad = ac
	goto G
w:
	W = int32(b7)
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	E = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = b + 444
	Z = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Z == 0 {
		goto l
	}
	if Y == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if bc == Y {
		goto O
	}
	F = 0
P:
	if F != 0 {
		bq = *(*float64)(unsafe.Add(a, uint32(b)+2856))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+2852))
		be = *(*int32)(unsafe.Add(a, uint32(b)+2848))
		bf = *(*int32)(unsafe.Add(a, uint32(b)+2844))
		I = F
		x = be
		r = bf
		y = bd
		G = bq
		J = X
		goto m
	}
	Fn21(m, E, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	F = Z
	goto P
u:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto v
}
func Fn330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bv, b, bw, bx, u, c, by, bz, bA, bB, v, bC, bD, bE, U, bF int32
	var V, W, bG, bH, bI, r, p, bJ, j, X, Y, bK, w, Z, aa, ab int32
	var F, x, bL, bM, bN, q, s, ac, bO, ad, bP, G, ae, af, bQ, bR int32
	var ag, bS, bT, bU, H, bV, ah, bW, ai, aj, bX, bY, bZ, ak, b0, b1 int32
	var b2, b3, al, b4, am, an, I, y, b5, b6, b7, b8, z, b9, ca, A int32
	var ao, ap, aq, e, cb, cc, ar, cd, ce, k, cf, t, J, as, K, cg int32
	var ch, ci, L, N, O, cj, ck, at, au, cl, P, av, cm, aw, cn, ax int32
	var ay, co, cp, cq, cr, cs, az, ct, aA, aB, cu, cv, aC, cw, aD, cx int32
	var Q, aE, aF, cy, cz, aG, cA, cB, cC, cD, cE int32
	var d, R, aH, cF, cG, cH, cI, cJ, cK, cL, cM, S, B, aI, cN, cO int64
	var cP, aJ, T, cQ, cR, aK, cS, aL, aM, aN, aO, aP, cT, cU, cV, cW int64
	var cX, aQ, aR, aS, aT, aU, aV, aW, C, aX, l, aY, aZ, a0, cY, f int64
	var cZ, c0, c1, c2, c3, c4, a1, c5, a2, a3, a4, c6, c7, a5, c8, c9 int64
	var a6, da, db, dc, a7, a8, dd, a9, de, df, dg, ba, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, bb, dr, ds, dt, bc, bd, be, bf, bg, bh int64
	var bi, D, bj, n, bk, bl, bm, du, bn, bo, g, dv, dw int64
	var o, bp, dx, dy, bq, E, dz, br, dA, dB, dC, dD, dE, bs, h, dF float64
	var bt, dG, dH, dI, dJ, dK, dL, dM, dN, bu, dO, dP, dQ, dR, i float64
	bv = m.G0
	b = bv - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bw-(b+1088)) < 131073 {
		goto h
	}
	Fn935(m, b+1088)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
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
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	bp = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	if R != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(bp) != 0 {
		goto i
	}
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	dx = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aH
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cF
	Fn2643(m, b+1024, b+576, 87824, 1272104)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bz != 7 {
		goto u
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto v
	}
u:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	Fn2643(m, b+1040, b+560, 87936, 1272176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cJ
	v = b + 1056
j:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	bq = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = o
	B = int64(*(*uint32)(unsafe.Add(a, uint32(v)+8)))
	E = *(*float64)(unsafe.Add(a, uint32(v)))
	if S != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(bq) != 0 {
		goto k
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	dz = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cN
	Fn2643(m, b+1008, b+528, 87936, 1272320)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
w:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cP
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aJ
	br = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	T = aJ & 4294967295
	if T != 7 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(br) == 0 {
		goto y
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = br
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto b
	}
	bE = 0
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	if U == bE {
		goto b
	}
	if uint32(l1) < uint32(U) {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	V = int32(uint32(l1) >> 5)
	W = bF + V&134217472 + V&224
	cQ = *(*int64)(unsafe.Add(a, uint32(W)))
	cR = *(*int64)(unsafe.Add(a, uint32(W)+16))
	if cQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cR^-1) == 0 {
		goto b
	}
z:
	bG = *(*int32)(unsafe.Add(a, _consts[15]))
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(l1)>>9)))) = uint8(bH)
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+2840)) = E
	if 3 <= uint32(base.I32_wrap_i64(B)) {
		goto l
	}
c:
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	dR = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(l0))) = dR
	m.G0 = b + 3136
	return
a:
	return
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cK
	Fn2643(m, b+928, b+592, 4208, 1272248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cM
	v = b + 1024
	goto j
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 0
	v = b + 1056
	goto j
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cO
	Fn2643(m, b+1008, b+544, 4208, 1272392)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto w
A:
	Fn2532(m, 42, 67560)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2532(m, 42, 67560)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	bd = 4646923167074353152
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	aC = b + 304
	i = *(*float64)(unsafe.Add(a, uint32(aC)))
	be = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	bf = be + -1
	if 3 < uint64(bf) {
		goto d
	}
	switch base.I32_wrap_i64(bf) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto D
	}
	bg = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bg) {
		goto E
	}
	bh = bg
F:
	D = bh
m:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = cz + q
	*(*int32)(unsafe.Add(a, uint32(aG))) = 1
	if D == 0 {
		goto G
	}
	bj = D
H:
	*(*int64)(unsafe.Add(a, uint32(aG+cy)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
	bk = 4646923167074353152
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bs
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	du = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	Fn798(m, b+928, b+288, b+272, b+256, b+240)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bo
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	Fn1015(m, b+816, b+224, b+208, b+192, b+176)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dw
	Fn2530(m, b+160)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cs = 0
	az = *(*int32)(unsafe.Add(a, _consts[13]))
	if az == cs {
		goto n
	}
	if uint32(l1) < uint32(az) {
		goto I
	}
	ct = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = int32(uint32(l1) >> 5)
	aB = ct + aA&134217472 + aA&224
	dr = *(*int64)(unsafe.Add(a, uint32(aB)))
	ds = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if dr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ds^-1) == 0 {
		goto n
	}
I:
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(l1)>>9)))) = uint8(cv)
n:
	goto c
y:
	if B != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	dA = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dA
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cS
	Fn2643(m, b+928, b+352, 87824, 1272464)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aM
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aN
	aO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	r = b + 336
	p = b + 320
	bJ = m.G0
	j = bJ - 32
	m.G0 = j
	aP = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if aP != 1 {
		goto J
	}
	cT = *(*int64)(unsafe.Add(a, uint32(p)+8))
	dB = *(*float64)(unsafe.Add(a, uint32(r)))
	dC = *(*float64)(unsafe.Add(a, uint32(p)))
	w = base.B2i32(cT == 1) & base.F64_eq(dB, dC)
e:
	m.G0 = j + 32
	Z = 72
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[3]))))
	F = aa * 12
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if uint32(bL) <= uint32(x) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = x + ab
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(x)>>4)))) = uint8(Z)
	q = x
L:
	s = u + q
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	bs = base.F64_convert_i32_u(q)
	if w != 0 {
		goto C
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	aR = 4644161193865379840
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	ac = b + 144
	h = *(*float64)(unsafe.Add(a, uint32(ac)))
	aS = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto f
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	aU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aU) {
		goto N
	}
	aV = aU
O:
	C = aV
p:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = bR + q
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	if C == 0 {
		goto P
	}
	aX = C
Q:
	*(*int64)(unsafe.Add(a, uint32(ag+bQ)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l
	aY = 4644161193865379840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bs
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	cY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
	Fn798(m, b+1072, b+128, b+112, b+96, b+80)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	Fn1015(m, b+672, b+64, b+48, b+32, b+16)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	Fn2530(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*float64)(unsafe.Add(a, uint32(c)+2840)) = E
	H = base.I32_wrap_i64(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+2848)) = uint8(H)
	if uint32(H) < 3 {
		bt = E
		ak = H
		goto R
	}
	bV = 0
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	if ah == bV {
		goto q
	}
	if uint32(l1) < uint32(ah) {
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	ai = int32(uint32(l1) >> 5)
	aj = bW + ai&134217472 + ai&224
	c3 = *(*int64)(unsafe.Add(a, uint32(aj)))
	c4 = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if c3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(c4^-1) == 0 {
		goto q
	}
S:
	bX = *(*int32)(unsafe.Add(a, _consts[15]))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(l1)>>9)))) = uint8(bY)
q:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	dF = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	bt = dF
	ak = bZ
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = bt
	a1 = base.I64_extend_i32_u(ak) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a1
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	Fn2643(m, b+928, b+512, 87936, 1272536)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	dG = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	Fn2643(m, b+928, b+496, 88784, 1272608)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+928))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	dI = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dI
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c8
	Fn2643(m, b+928, b+480, 88800, 1272680)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+928))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	dK = *(*float64)(unsafe.Add(a, uint32(c)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dK
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	da = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = da
	Fn2643(m, b+928, b+464, 88816, 1272752)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+928))
	db = *(*int64)(unsafe.Add(a, uint32(b)+936))
	al = b + 944
	b4 = 5
	am = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[3]))))
	I = am * 12
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(b5) <= uint32(y) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = y + an
	b6 = *(*int32)(unsafe.Add(a, _consts[6]))
	b7 = 7
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(y)>>4)))) = uint8(b7)
	z = y
U:
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(z)
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ca + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(b4)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(b9)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	ao = z + 16
	ap = 2147483647
	if uint32(ao) < uint32(ap) {
		goto V
	}
	aq = ap
W:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aq
	dM = *(*float64)(unsafe.Add(a, uint32(b)+944))
	e = u + base.I32_trunc_sat_f64_u(dM)
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dN
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(c9)
	cb = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cb)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dH
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dJ
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = dL
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	cc = 5
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cc)
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	if ar != 0 {
		goto X
	}
	cd = 0
	ce = m.G0
	k = ce - 32
	m.G0 = k
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[29])))
	J = Fn2603(m, t, t)
	a = m.M
	as = t << 3
	if as == cd {
		goto Y
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*int32)(unsafe.Add(a, uint32(K+J)+4))
	base.MemoryCopy(m, K+cg, K+100904, as)
Y:
	if t < 1 {
		goto Z
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	L = 100904
	N = ch
	O = ci
aa:
	a7 = *(*int64)(unsafe.Add(a, uint32(O+L)))
	if a7&-8796093022208 != -1618481116086272 {
		at = O
		goto ab
	}
	cj = Fn2612(m, base.I32_wrap_i64(a7))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_convert_i32_u(cj)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a8
	dd = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = dd
	Fn2609(m, J, N, k)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	at = ck
ab:
	au = N + 1
	if t != au {
		L = L + 8
		N = au
		O = at
		goto aa
	}
Z:
	m.G0 = k + 32
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(J)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	de = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dg
	Fn1487(m, b+928, b+448, 1065680, b+432)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
ac:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	bu = *(*float64)(unsafe.Add(a, uint32(c)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = o
	if P != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(bu) != 0 {
		goto r
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+944))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2736)))
	dP = *(*float64)(unsafe.Add(a, uint32(c)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dP
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(av) & 255
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(ba)
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto g
	}
	cm = 0
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	if aw == cm {
		goto g
	}
	if uint32(l1) < uint32(aw) {
		goto ad
	}
	cn = *(*int32)(unsafe.Add(a, _consts[14]))
	ax = int32(uint32(l1) >> 5)
	ay = cn + ax&134217472 + ax&224
	dh = *(*int64)(unsafe.Add(a, uint32(ay)))
	di = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if dh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(di^-1) == 0 {
		goto g
	}
ad:
	co = *(*int32)(unsafe.Add(a, _consts[15]))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(l1)>>9)))) = uint8(cp)
g:
	if av&255 == 0 {
		goto B
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	Fn1562(m, b+992, b+384, 87936, b+368, 1272824, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
J:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = base.I32_wrap_i64(aP)
	if Y&-129 != 67 {
		goto ae
	}
	if X&-129 == 67 {
		cU = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = cV
		cW = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(j))) = cW
		cX = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cX
		bK = Fn2625(m, j+16, j)
		a = m.M
		w = bK
		goto e
	}
ae:
	if Y != X {
		w = 0
		goto e
	}
	dD = *(*float64)(unsafe.Add(a, uint32(r)))
	dE = *(*float64)(unsafe.Add(a, uint32(p)))
	w = base.B2i32(base.I32_trunc_sat_f64_u(dD) == base.I32_trunc_sat_f64_u(dE))
	goto e
K:
	bN = Fn2534(m, ab, Z)
	a = m.M
	q = bN
	goto L
f:
	C = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto p
M:
	if base.F64_ge(h, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
af:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto s
	}
	af = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
ag:
	C = base.I64_extend_i32_u(af) | -2212217395085312
	goto p
N:
	aV = 9221120237041090560
	goto O
s:
	bO = 0
	ad = Fn2512(m, bO, 4)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ad + bP
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(h, float64(0))
	if uint64(aW) < 4294967296 {
		goto ah
	}
	ae = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ae
	af = ad
	goto ag
ah:
	ae = 1
	goto ai
P:
	aX = -2243003720663040
	goto Q
T:
	b8 = Fn2534(m, an, 7)
	a = m.M
	z = b8
	goto U
V:
	aq = ao
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ar)
	goto ac
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bu
	if P == 0 {
		goto A
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dq
	Fn1562(m, b+992, b+416, 4208, b+400, 1272896, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(c)+2856)) = dQ
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(bb)
	if uint32(base.I32_wrap_i64(bb)) < 3 {
		goto c
	}
	goto l
d:
	D = be<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto m
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
aj:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto t
	}
	aF = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
ak:
	D = base.I64_extend_i32_u(aF) | -2212217395085312
	goto m
E:
	bh = 9221120237041090560
	goto F
t:
	cw = 0
	aD = Fn2512(m, cw, 4)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aD + cx
	bi = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(i, float64(0))
	if uint64(bi) < 4294967296 {
		goto al
	}
	aE = 2
am:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aE
	aF = aD
	goto ak
al:
	aE = 1
	goto am
G:
	bj = -2243003720663040
	goto H
}
func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, a0, a1, G, H, I, w, l, a2, a3, a4, j int32
	var n, J, a5, K, a6, x, L, N, a7, a8, O, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, P, bk, bl, bm, Q, bn, bo, o, bp, bq int32
	var br, bs, bt, bu, bv, R, bw, bx, by, S, T, y, p, bz, bA, bB int32
	var bC, i, U, bD, q, V, bE, W, bF, z, X, Y, bG, bH, Z, aa int32
	var bI, ab, bJ, A, ac, ad, bK, ae, bL, B, C, D, bM int32
	var c, bN, bO, af, bP, ag, ah, ai, aj, ak, al, am, r, an, h, ao int64
	var ap, aq, bQ, ar, as, d, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var at, au, b1, b2, av, aw, b3, b4, ax, ay, az, aA, b5, b6, b7, b8 int64
	var b9, ca, k, E, cb, cc, cd, ce, s, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, F, cp, cq, cr, cs, ct, cu, cv, cw, aB, aC, t, cx int64
	var cy, cz, cA, aD, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aE, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aF, aG int64
	var aH, aI, aJ, u, aK, c0, c1, aL, aM, aN, aO, aP, v, aQ, c2, c3 int64
	var c4, c5, c6, c7, c8, c9 int64
	var da, e, db, aR, aS, dc, aT, aU, dd, aV, f, g, de float64
	aW = m.G0
	b = aW - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aX-(b+1072)) < 131073 {
		goto g
	}
	Fn935(m, b+1072)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	c = 0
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
	Fn330(m, b+1056, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bO
	Fn2643(m, b+1024, b+688, 88816, 1279736)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = af
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bP
	switch base.I32_wrap_i64(af) {
	case 0:
		goto r
	default:
	case 7:
		goto s
	}
t:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	Fn1562(m, b+880, b+512, 89168, b+496, 1279808, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b0
	Fn2643(m, b+880, b+480, 89152, 1279880)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	Fn2643(m, b+880, b+464, 68600, 1279952)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = av
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	Fn2643(m, b+880, b+448, 87936, 1280024)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ax
	bh = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if bh != 7 {
		goto u
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto v
	}
u:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	Fn1562(m, b+880, b+432, 68600, b+416, 1280096, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	Fn2643(m, b+880, b+400, 4208, 1280168)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	aR = *(*float64)(unsafe.Add(a, uint32(b)+992))
	P = base.I32_wrap_i64(k)
b:
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	Fn2643(m, b+944, b+384, 73920, 1280240)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	ci = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ck
	Fn1720(m, b+880, b+368, b+352, b+336, b+320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	Fn2643(m, b+928, b+304, 4208, 1280312)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	cp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cp
	aS = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if F != 1 {
		goto w
	}
	if k != 1 {
		goto b
	}
	if base.F64_ne(aS, aR) != 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(l1)
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	o = bo + l1
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cu
	dc = *(*float64)(unsafe.Add(a, uint32(o)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dc
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn2643(m, b+880, b+256, 87936, 1280384)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aC
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	cx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	Fn1720(m, b+912, b+240, b+224, b+208, b+192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aD+-1) {
		goto x
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto c
	}
i:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if bt == 0 {
		goto y
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	Fn1562(m, b+880, b+160, 87936, b+144, 1280456, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	Fn2643(m, b+880, b+128, 88800, 1280528)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aE
	cL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cL
	if base.I32_wrap_i64(aE) == 7 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
j:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	Fn1562(m, b+880, b+80, 89192, b+64, 1280672, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cX
v:
	by = 2
	S = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[3]))))
	y = S * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(bz) <= uint32(p) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = p + T
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	bB = 72
	*(*uint8)(unsafe.Add(a, uint32(bA+int32(uint32(p)>>4)))) = uint8(bB)
	i = p
B:
	U = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	q = bD + i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	cY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	V = b + 48
	f = *(*float64)(unsafe.Add(a, uint32(V)))
	aF = *(*int64)(unsafe.Add(a, uint32(V)+8))
	aG = aF + -1
	if 3 < uint64(aG) {
		goto d
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto C
	}
	aH = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aH) {
		goto D
	}
	aI = aH
E:
	u = aI
k:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bH + i
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	if u == 0 {
		goto F
	}
	aK = u
G:
	*(*int64)(unsafe.Add(a, uint32(Z+bG)+16)) = aK
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	aa = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(aa)))
	aL = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	aM = aL + -1
	if 3 < uint64(aM) {
		goto e
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto H
	}
	aN = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aN) {
		goto I
	}
	aO = aN
J:
	v = aO
l:
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bK + i
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	if v == 0 {
		goto K
	}
	aQ = v
L:
	*(*int64)(unsafe.Add(a, uint32(ae+8)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(i)
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bL == 0 {
		goto M
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	B = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C < 6 {
		goto m
	}
	if C&2147483519 == 67 {
		goto m
	}
	de = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(de) != 0) != 0 {
		D = B
		goto N
	}
m:
	D = b
N:
	c6 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
O:
	m.G0 = b + 3120
	return
a:
	return
r:
	Fn2532(m, 42, 67560)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	da = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(da) != 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = 72
	H = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	w = H * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(a2) <= uint32(l) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = l + I
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(l)>>4)))) = uint8(G)
	j = l
Q:
	n = a1 + j
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	ag = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	J = b + 672
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	ai = *(*int64)(unsafe.Add(a, uint32(J)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	r = al
n:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a8 + j
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if r == 0 {
		goto U
	}
	an = r
V:
	*(*int64)(unsafe.Add(a, uint32(O+a7)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	ao = 4644178786051424256
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(j)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bQ
	Fn798(m, b+880, b+656, b+640, b+624, b+608)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = as
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	Fn1015(m, b+800, b+592, b+576, b+560, b+544)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	Fn2530(m, b+528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	a4 = Fn2534(m, I, G)
	a = m.M
	j = a4
	goto Q
f:
	r = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
R:
	if base.F64_ge(e, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
W:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
X:
	r = base.I64_extend_i32_u(N) | -2212217395085312
	goto n
S:
	al = 9221120237041090560
	goto T
o:
	a5 = 0
	K = Fn2512(m, a5, 4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = K + a6
	am = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(e, float64(0))
	if uint64(am) < 4294967296 {
		goto Y
	}
	L = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L
	N = K
	goto X
Y:
	L = 1
	goto Z
U:
	an = -2243003720663040
	goto V
y:
	Fn2532(m, 42, 67560)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto h
w:
	Q = base.I32_wrap_i64(F)
	if Q&-129 != 67 {
		goto ab
	}
	if P&-129 == 67 {
		goto ac
	}
ab:
	if Q != P {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aS) != base.I32_trunc_sat_f64_u(aR) {
		goto b
	}
	goto h
ac:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	bn = Fn2625(m, b+288, b+272)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto aa
c:
	bs = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+2928)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(o)+2920)) = 4607182418800017408
	goto i
x:
	if aD == 0 {
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	br = Fn2518(m, b+176)
	a = m.M
	if br != 0 {
		goto i
	}
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	R = base.I32_trunc_sat_f64_u(dd)
	if R != 0 {
		goto ad
	}
	aV = float64(1)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aV
	if R != 0 {
		goto j
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	Fn1562(m, b+880, b+112, 88784, b+96, 1280600, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cR
	goto j
ad:
	aV = float64(0)
	goto ae
A:
	bC = Fn2534(m, T, 72)
	a = m.M
	i = bC
	goto B
d:
	u = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
C:
	if base.F64_ge(f, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	Y = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ag:
	u = base.I64_extend_i32_u(Y) | -2212217395085312
	goto k
D:
	aI = 9221120237041090560
	goto E
p:
	bE = 0
	W = Fn2512(m, bE, 4)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	z = W + bF
	aJ = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(f, float64(0))
	if uint64(aJ) < 4294967296 {
		goto ah
	}
	X = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	Y = W
	goto ag
ah:
	X = 1
	goto ai
F:
	aK = -2243003720663040
	goto G
e:
	v = aL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
H:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
aj:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ak:
	v = base.I64_extend_i32_u(ad) | -2212217395085312
	goto l
I:
	aO = 9221120237041090560
	goto J
q:
	bI = 0
	ab = Fn2512(m, bI, 4)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ab + bJ
	aP = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(g, float64(0))
	if uint64(aP) < 4294967296 {
		goto al
	}
	ac = 2
am:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	ad = ab
	goto ak
al:
	ac = 1
	goto am
K:
	aQ = -2243003720663040
	goto L
M:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	goto O
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, an, s, y, ao, ap, aq, ar, z, A, B, t, k int32
	var as, at, au, j, l, C, av, D, aw, u, E, F, ax, ay, G, az int32
	var aA, aB, aC, aD, v, h, aE, aF, aG, aH, H, I, e, J, w, aI int32
	var aJ, aK, K, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, L, n, aV int32
	var aW, aX, o int32
	var c, N, O, aY, aZ, a0, a1, a2, P, Q, a3, a4, a5, a6, a7, a8 int64
	var R, S, T, U, V, p, W, X, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var q, Y, bx, by, bz, bA, bB, bC, g, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, Z, aa, bV, ab, bW int64
	var bX, bY, ac, ad, bZ, b0, ae, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, af, cU int64
	var cV, ag int64
	var cW, d, cX, f, cY, ah, i, ai, x, aj, r, cZ, c0, c1, c2 float64
	_ = aE
	ak = m.G0
	b = ak - 2928
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+848)) < 131073 {
		goto g
	}
	Fn935(m, b+848)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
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
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if N != 72 {
		goto p
	}
	an = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = s + base.I32_trunc_sat_f64_u(cW)
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ao)
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	aY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	ap = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ap == an {
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	Fn2643(m, b+768, b+592, 68512, 1091528)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	Fn1713(m, b+800, b+576, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	be = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bf
	v = s
s:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cX = *(*float64)(unsafe.Add(a, uint32(b)+832))
	h = base.I32_wrap_i64(N)
	aE = base.B2i32(h != 72)
	q = bw
	f = cX
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Y
	if q != Y {
		goto u
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto h
	}
b:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2928
	return
a:
	return
p:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bh
	Fn1721(m, b+816, b+672)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	Fn2643(m, b+720, b+656, 68512, 1467656)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bt
	Fn1713(m, b+2912, b+640, b+624, b+608)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bv
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	v = aD
	goto s
q:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	A = 72
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	t = z * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	as = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(as) <= uint32(k) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = k + B
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(k)>>4)))) = uint8(A)
	j = k
w:
	l = s + j
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a8
	C = b + 528
	d = *(*float64)(unsafe.Add(a, uint32(C)))
	R = *(*int64)(unsafe.Add(a, uint32(C)+8))
	S = R + -1
	if 3 < uint64(S) {
		goto c
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto x
	}
	T = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(T) {
		goto y
	}
	U = T
z:
	p = U
i:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ay + j
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	if p == 0 {
		goto A
	}
	W = p
B:
	*(*int64)(unsafe.Add(a, uint32(G+ax)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(j)
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	Fn1167(m, b+2912, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bd
	goto r
v:
	au = Fn2534(m, B, A)
	a = m.M
	j = au
	goto w
c:
	p = R<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto i
x:
	if base.F64_ge(d, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
D:
	p = base.I64_extend_i32_u(F) | -2212217395085312
	goto i
y:
	U = 9221120237041090560
	goto z
j:
	av = 0
	D = Fn2512(m, av, 4)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	u = D + aw
	V = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(d, float64(0))
	if uint64(V) < 4294967296 {
		goto E
	}
	E = 2
F:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	F = D
	goto D
E:
	E = 1
	goto F
A:
	W = -2243003720663040
	goto B
h:
	if q == 1 {
		ah = f
		goto G
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	Fn1032(m, b+2912, b+448)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ah = cY
G:
	i = base.F64_add(ah, float64(-1))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
I:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	e = int32(uint32(I) >> 1)
	r = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = r
	if h != 72 {
		goto J
	}
	if e == 2147483647 {
		goto K
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = base.I32_trunc_sat_f64_u(cZ)
	w = v + J
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aI) <= uint32(e) {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aJ) <= uint32(e) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = *(*int64)(unsafe.Add(a, uint32(v+aK+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = g
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bV
	if base.I32_wrap_i64(aa) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(J)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	Fn1614(m, b+784, b+368, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
M:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bY
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b0
	Fn417(m, b+2912, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 0
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ae
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if b1 != ae {
		goto N
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.F64_gt(c0, float64(0)) == 0 {
		goto b
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = r
	if h == 72 {
		goto P
	}
	if h != 0 {
		goto Q
	}
	Fn2532(m, 42, 67560)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	aF = Fn2637(m, b+480, b+464)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != -1 {
		goto b
	}
	goto h
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		H = 0
		goto R
	}
	ai = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ai)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto S
	}
	aj = x
T:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aj))
R:
	I = H
	goto I
S:
	aj = base.F64_add(x, ai)
	goto T
d:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Z
	goto e
J:
	if h&-129 != 67 {
		goto U
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bM
	Fn1117(m, b+2912, b+400, b+384)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	goto f
K:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	Fn1714(m, b+2912, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bI
	goto f
L:
	if g&4398046511104 != 0 {
		K = b + 2912
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
U:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	Fn1714(m, b+2912, b+432, b+416)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bU
	goto f
N:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	aQ = Fn2637(m, b+288, b+272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto b
	}
	goto O
k:
	if base.I32_wrap_i64(q) != 1 {
		goto V
	}
	if h != 72 {
		goto W
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto l
	}
	n = base.I32_trunc_sat_f64_u(f)
X:
	if 2147483646 < uint32(n) {
		goto m
	}
	if base.F64_ne(f, base.F64_convert_i32_u(n)) != 0 {
		goto m
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	Fn2609(m, base.I32_trunc_sat_f64_u(c2), n, b)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cv
n:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cD
	o = b + 768
o:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = r
	cU = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cV
	q = af
	f = r
	goto t
Q:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cp
	Fn1157(m, b+2912, b+192, b+176, b+160)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
	goto k
P:
	if e == 2147483647 {
		goto Y
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b7
	Fn2609(m, base.I32_trunc_sat_f64_u(c1), e, b+256)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b9
Z:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	goto k
Y:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	Fn1157(m, b+2912, b+240, b+224, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ch
	goto Z
V:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	Fn1157(m, b+2912, b+144, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cT
	o = b + 752
	goto o
W:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	Fn1157(m, b+2912, b+96, b+80, b+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cL
	o = b + 768
	goto o
l:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aa
	}
	L = 0
ab:
	n = L
	goto X
aa:
	L = -1
	goto ab
m:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	Fn1157(m, b+752, b+48, b+32, b+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn935(m, b+832)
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
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1568)))
	cT = *(*float64)(unsafe.Add(a, uint32(d)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bw
	Fn1714(m, b+720, b+624, b+608)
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
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1584)))
	cV = *(*float64)(unsafe.Add(a, uint32(d)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	bC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	Fn1714(m, b+704, b+544, b+528)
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
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1584)))
	ar = *(*float64)(unsafe.Add(a, uint32(d)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn1714(m, b+768, b+496, b+480)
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
	aK = Fn1189(m, b+464)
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
	aO = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn1036(m, b+816, b+448)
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
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn1554(m, b+672, b+432, b+416)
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
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1568)))
	cU = *(*float64)(unsafe.Add(a, uint32(d)+1560))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = W
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	Fn1714(m, l0, b+576, b+560)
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
	aF = Fn2518(m, b+592)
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
	aI = Fn2518(m, b+512)
	a = m.M
	if aI != 0 {
		goto y
	}
	goto h
z:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn2643(m, b+752, b+384, 67016, 1467872)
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
	Fn1713(m, b+784, b+368, b+352, b+336)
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
	cX = *(*float64)(unsafe.Add(a, uint32(d)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cX
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	Fn1121(m, b+688, b+304, b+288)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cY, float64(0)) != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1568)))
	ay = *(*float64)(unsafe.Add(a, uint32(d)+1560))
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
	Fn2622(m, c+32, c)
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
	Fn2532(m, 42, 67560)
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
	a6 = Fn2518(m, b+400)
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
	a9 = Fn2518(m, b+320)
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
	Fn1714(m, b+688, b+208, b+192)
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
	Fn1117(m, b+688, b+176, b+160)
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
	Fn1614(m, b+688, b+240, j)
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
	Fn1714(m, b+688, b+272, b+256)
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
		Fn2513(m, f, l)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
X:
	Fn2532(m, 42, 67560)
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
	Fn1157(m, b+688, b+144, b+128, b+112)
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
	Fn1157(m, b+688, b+32, b+16, b)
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
	Fn2609(m, base.I32_trunc_sat_f64_u(ay), w, b+48)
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
	Fn1157(m, b+688, b+96, b+80, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ak, b, al, am, g, e, an, x, ao, ap, aq, ar, as, y, o, z int32
	var h, A, p, at, au, av, B, aw, ax, ay, az, aA, j, C, aB, aC int32
	var D, E, aD, aE, k, F, aF, G, H, q, aG, I, l, aH, aI, aJ int32
	var J, r, aK, aL, aM, aN, aO, aP int32
	var c, K, aQ, aR, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, L, N, bd, O, be, bf int64
	var bg, P, Q, s, bh, bi, bj, bk, bl, bm, R, S, bn, bo, bp, bq int64
	var br, bs, t, bt, bu, bv, bw, bx, T, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, U, V, W, X, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, Y, Z, bU, bV, bW, bX, bY, bZ, aa int64
	var ab, ac, d, f, ad, b0, ae, u, v, af, ag, w, ah, ai, n, aj float64
	var b1, b2 float64
	ak = m.G0
	b = ak - 2832
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(al-(b+752)) < 131073 {
		goto j
	}
	Fn935(m, b+752)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	e = g + l1
	ab = base.F64_convert_i32_u(l1)
	ac = float64(0)
	d = ac
	f = ac
p:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = f
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	x = g + an
	K = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	ad = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ad
	if K != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ad))))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ao)
r:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if aS != 1 {
		goto s
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_lt(f, b0) != 0 {
		goto k
	}
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	J = g + aJ
	aj = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aj
	r = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(r)
	if r != 72 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aj))
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	Fn1115(m, b+2816, b+464, b+448, b+432)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
v:
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	Fn2643(m, b+2816, b+416, 97304, 1196144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b1
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	Fn1713(m, b+2816, b+400, b+384, b+368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto w
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
x:
	m.G0 = b + 2832
	return
a:
	return
q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	Fn1721(m, b+688, b+544)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
k:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = f
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	y = g + as
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[32]))))
	ae = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(o)
	if o != 72 {
		goto y
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(f)
z:
	if 2147483646 < uint32(h) {
		goto m
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto m
	}
	A = base.I32_trunc_sat_f64_u(ae)
	p = g + A
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(at) <= uint32(h) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(au) <= uint32(h) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+av+h<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = i
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bd
	if base.I32_wrap_i64(N) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(A)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	be = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	Fn1614(m, b+608, b+256, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
B:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn2643(m, b+2816, b+240, 91960, 1195856)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = v
	if s != 1 {
		goto C
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(u, v) != 0 {
		goto g
	}
b:
	T = 37
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(G)
	H = g + G
	q = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[32]))))
	ai = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = d
	if q == 72 {
		goto D
	}
	if q != 0 {
		goto E
	}
	Fn2532(m, 42, 67560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	aq = Fn2637(m, b+528, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto t
	}
	goto k
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = L
	goto e
y:
	if o&127 != 67 {
		goto F
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	Fn1117(m, b+2816, b+320, b+304)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a6
	goto f
l:
	if base.F64_gt(f, float64(0)) != 0 {
		goto G
	}
	z = 0
H:
	h = z
	goto z
G:
	z = -1
	goto H
m:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	Fn1714(m, b+624, b+288, b+272)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto f
A:
	if i&4398046511104 != 0 {
		B = b + 2816
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
F:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	Fn1714(m, b+2816, b+352, b+336)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	goto f
c:
	d = n
	f = base.F64_add(f, float64(1))
	goto p
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bm
	Fn2643(m, b+656, b+192, 91984, 1195928)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+656))
	S = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if S != 1 {
		goto I
	}
	if R != 1 {
		goto b
	}
	if base.F64_eq(ag, af) != 0 {
		goto h
	}
	goto b
C:
	C = base.I32_wrap_i64(s)
	if C&-129 != 67 {
		goto J
	}
	if j&127 == 67 {
		goto K
	}
J:
	if C != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(v) {
		goto g
	}
	goto b
K:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	aB = Fn2625(m, b+224, b+208)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto g
h:
	br = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	Fn2643(m, b+2816, b+144, 92000, 1196000)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ab
	w = *(*float64)(unsafe.Add(a, uint32(e)+24))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = w
	ah = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if t != 1 {
		goto L
	}
	if k != 1 {
		goto b
	}
	if base.F64_ne(ah, w) != 0 {
		goto b
	}
	n = d
	goto c
I:
	D = base.I32_wrap_i64(R)
	E = base.I32_wrap_i64(S)
	if E&-129 != 67 {
		goto M
	}
	if D&-129 == 67 {
		goto N
	}
M:
	if E != D {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ag) == base.I32_trunc_sat_f64_u(af) {
		goto h
	}
	goto b
N:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	aD = Fn2625(m, b+176, b+160)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto h
L:
	F = base.I32_wrap_i64(t)
	if F&-129 != 67 {
		goto O
	}
	if k&127 == 67 {
		goto P
	}
O:
	if F != k {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(w) {
		goto b
	}
	n = d
	goto c
P:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bx
	aF = Fn2625(m, b+128, b+112)
	a = m.M
	if aF != 0 {
		n = d
		goto c
	}
	goto b
i:
	n = base.F64_add(d, float64(1))
	goto c
E:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn1157(m, b+2816, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
D:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	l = base.I32_trunc_sat_f64_u(d)
Q:
	if 2147483646 < uint32(l) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto o
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	Fn2609(m, base.I32_trunc_sat_f64_u(ai), l, b+48)
	a = m.M
	goto i
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	I = 0
S:
	l = I
	goto Q
R:
	I = -1
	goto S
o:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	Fn1157(m, b+2816, b+96, b+80, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
T:
	Fn2532(m, 42, 67560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if r == 0 {
		goto T
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	Fn1562(m, b+2816, b+496, 304, b+480, 1196072, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto v
w:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto x
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, aq, i, ar, f, as, at, au, t, av, aw, ax, u int32
	var ay, az, aA, v, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ, x, h int32
	var aK, aL, e, y, k, aM, aN, aO, z, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, A, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var j, bb, bc, bd, B, C, D, be, bf, E, F, bg, bh, G, H, bi int64
	var bj, bk, bl, l, I, J, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var K, L, bw, bx, by, bz, bA, bB, N, g, O, P, bC, bD, bE, bF int64
	var bG, bH, bI, Q, bJ, bK, bL, n, bM, bN, bO, bP, bQ, o, bR, bS int64
	var bT, bU, bV, p, bW, bX, bY, bZ, b0, R, b1, S, T, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, U, V, cc, cd, q, ce, cf, cg, ch int64
	var ci, r, cj, ck, cl, cm, cn, W, co, cp, cq, X, Y, cr, cs, ct int64
	var Z, aa int64
	var d, cu, cv, cw, s, ab, cx, cy, ac, ad, ae, af, ag, ah, ai, aj float64
	var ak, al, cz, am, cA, c float64
	an = m.G0
	b = an - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+768)) < 131073 {
		goto h
	}
	Fn935(m, b+768)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
h:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	d = float64(0)
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bb != 1 {
		goto l
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(cu, float64(1)) != 0 {
		c = d
		goto a
	}
l:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bd
	Fn2643(m, b+2816, b+624, 88104, 1120040)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if B == 0 {
		goto m
	}
	if B != 7 {
		c = d
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.I32_trunc_sat_f64_u(cv) != 0 {
		c = d
		goto a
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i|128 != 195 {
		c = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = ar + base.I32_trunc_sat_f64_u(cw)
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	switch as + -4 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		c = d
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2832
	return
b:
	return
q:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	T = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = T
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	aY = Fn2625(m, b+240, b+224)
	a = m.M
	if aY == 0 {
		c = d
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	Fn2643(m, b+2816, b+208, 88160, 1120328)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if b6&4294967167 != 67 {
		c = d
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	Fn2643(m, b+752, b+192, 88152, 1120400)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if b9&4294967167 != 67 {
		c = d
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	Fn2643(m, b+2816, b+176, 88152, 1120472)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	A = 0
	a2 = Fn2624(m, b+160, A, A)
	a = m.M
	if a2 != 0 {
		c = d
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cd
	Fn2643(m, b+2816, b+144, 88168, 1120544)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	if 1 < uint64(q+-1) {
		goto r
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto d
	}
	c = d
	goto a
i:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bz
	Fn2643(m, b+752, b+544, 88232, 1120976)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if x == 6 {
		c = d
		goto a
	}
	if x != 33 {
		goto s
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	h = b + 640
	aK = 0
	aL = m.G0
	e = aL - 48
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	cx = *(*float64)(unsafe.Add(a, uint32(b+528)))
	k = y + base.I32_trunc_sat_f64_u(cx)
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM == aK {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aN != 0 {
		goto u
	}
t:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = N
c:
	P = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P
	bC = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bC
	z = base.I32_wrap_i64(P)
	if z == 33 {
		goto v
	}
	if z != 6 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665034322607079424
j:
	m.G0 = e + 48
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	aP = Fn2624(m, b+512, 7560, 8)
	a = m.M
	if aP != 0 {
		c = d
		goto a
	}
s:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	Fn2643(m, b+2816, b+496, 88232, 1121048)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	if base.I32_wrap_i64(Q) == 5 {
		c = d
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn2643(m, b+2816, b+480, 88168, 1121120)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	if 1 < uint64(n+-1) {
		goto x
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		goto e
	}
	c = d
	goto a
y:
	if l == 0 {
		c = d
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bx
	aI = Fn2518(m, b+560)
	a = m.M
	if aI == 0 {
		c = d
		goto a
	}
	goto i
z:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	J = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	aD = Fn2625(m, b+368, b+352)
	a = m.M
	if aD == 0 {
		c = d
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	Fn2643(m, b+2816, b+336, 72968, 1120112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if bq&4294967167 != 67 {
		c = d
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	Fn2643(m, b+752, b+320, 88152, 1120184)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bt&4294967167 != 67 {
		c = d
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bv
	Fn2643(m, b+2816, b+304, 88152, 1120256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	w = 0
	aH = Fn2624(m, b+288, w, w)
	a = m.M
	if aH != 0 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
p:
	if i != 195 {
		goto A
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	v = az
B:
	if v != 115 {
		c = d
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	aB = Fn2625(m, b+608, b+592)
	a = m.M
	if aB == 0 {
		c = d
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	Fn2643(m, b+2816, b+576, 88232, 1120904)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = s
	if 1 < uint64(l+-1) {
		goto y
	}
	ab = float64(0)
	if base.F64_gt(s, ab)|base.F64_lt(s, ab) == 1 {
		goto i
	}
	c = d
	goto a
o:
	if i != 195 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	u = aw
D:
	switch u&65535 + -115 {
	case 0:
		goto z
	case 1:
		goto E
	default:
		c = d
		goto a
	}
n:
	if i != 195 {
		goto F
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	t = at
G:
	switch t&65535 + -108 {
	case 0:
		goto q
	case 1:
		goto H
	default:
		c = d
		goto a
	}
F:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	t = au
	goto G
H:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	D = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = D
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	av = Fn2625(m, b+16, b)
	a = m.M
	if av == 0 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
C:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	u = ax
	goto D
E:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	F = 4680793073012178944
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	ay = Fn2625(m, b+272, b+256)
	a = m.M
	if ay == 0 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
A:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	v = aA
	goto B
u:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(y+aO)))
	if g == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = O
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = O
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
		goto c
	}
	if g&4398046511104 != 0 {
		Fn2513(m, e+32, g)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665051914793123840
	goto j
v:
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bE
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	cy = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cy))
	goto j
e:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn2643(m, b+2816, b+448, 88184, 1121192)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	if 1 < uint64(o+-1) {
		goto I
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+752))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto f
	}
	c = d
	goto a
x:
	if n == 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	aS = Fn2518(m, b+464)
	a = m.M
	if aS != 0 {
		c = d
		goto a
	}
	goto e
f:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	Fn2643(m, b+2816, b+416, 88248, 1121264)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bW
	if 1 < uint64(p+-1) {
		goto J
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto k
	}
	c = d
	goto a
I:
	if o == 0 {
		goto f
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	aU = Fn2518(m, b+432)
	a = m.M
	if aU != 0 {
		c = d
		goto a
	}
	goto f
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	Fn2643(m, b+2816, b+384, 88248, 1121336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b1
	if R&4294967167 != 67 {
		c = d
		goto a
	}
	c = float64(1)
	goto a
J:
	if p == 0 {
		c = d
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	aW = Fn2518(m, b+400)
	a = m.M
	if aW == 0 {
		c = d
		goto a
	}
	goto k
d:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	Fn2643(m, b+2816, b+112, 88184, 1120616)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cj
	if 1 < uint64(r+-1) {
		goto K
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+752))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto g
	}
	c = d
	goto a
r:
	if q == 0 {
		goto d
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	a4 = Fn2518(m, b+128)
	a = m.M
	if a4 != 0 {
		c = d
		goto a
	}
	goto d
g:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	Fn2643(m, b+2816, b+80, 88160, 1120688)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cz
	W = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	co = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	a8 = Fn2624(m, b+64, 88200, 10)
	a = m.M
	if a8 != 0 {
		goto L
	}
	c = float64(1)
	goto a
K:
	if r == 0 {
		goto g
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	a6 = Fn2518(m, b+96)
	a = m.M
	if a6 != 0 {
		c = d
		goto a
	}
	goto g
L:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	Fn2643(m, b+2816, b+48, 88216, 1120760)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	Fn2643(m, b+2816, b+32, 72968, 1120832)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	Z = ct & 4294967167
	if Z == 67 {
		goto M
	}
	if Z == 67 {
		goto N
	}
	am = float64(0)
O:
	c = am
	goto a
M:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		c = float64(1)
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.F64_convert_i32_u(base.B2i32(aa == 7) & base.B2i32(base.I32_trunc_sat_f64_u(cA) == 0))
	goto a
N:
	am = float64(1)
	goto O
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, j, c, k, aG, aH, l, aI, aJ, aK, aL, aM, aN int32
	var z, aO, A, B, aP, aQ, aR, aS, C, aT, D, E, aU, aV, aW, aX int32
	var F, aY, G, H, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, n, bn, bo, bp int32
	var bq, br, bs, bt, I, J, K, o, f, bu, bv, bw, e, g, L, bx int32
	var N, by, p, O, P, bz, bA, Q, bB int32
	var h, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, R, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var q, b6, b7, b8, b9, S, ca, cb, cc, cd, r, ce, cf, cg, ch, ci int64
	var s, cj, ck, cl, cm, cn, T, co, cp, cq, cr, t, cs, ct, cu, cv int64
	var cw, U, cx, cy, cz, V, W, cA, cB, cC, cD, cE, cF, X, Y, cG int64
	var cH, cI, cJ, Z, aa, cK, cL, cM, cN, cO, cP, cQ, cR, u, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, ab, ac, ad, ae, af, i, ag, ah, c1 int64
	var v, ai, aj, w, ak, al, am, x, an, ao, ap, aq, ar, as, at, au float64
	var av, aw, ax, c2, ay, az, y, aA, aB, aC, d float64
	aD = m.G0
	b = aD - 2688
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aE-(b+608)) < 131073 {
		goto n
	}
	Fn935(m, b+608)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1312)))
	v = *(*float64)(unsafe.Add(a, uint32(c)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto y
	}
	ai = float64(0)
	if base.F64_gt(v, ai)|base.F64_lt(v, ai) == 1 {
		goto o
	}
p:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	a2 = Fn2624(m, b+448, 89512, 5)
	a = m.M
	if a2 != 0 {
		goto z
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	a3 = Fn2624(m, b+432, 84744, 8)
	a = m.M
	if a3 != 0 {
		goto A
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	a4 = Fn2624(m, b+64, 90320, 14)
	a = m.M
	if a4 != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 2688
	return
a:
	return
o:
	aj = base.F64_convert_i32_u(l1)
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	aH = Fn2624(m, b+528, 90320, 14)
	a = m.M
	if aH != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aj
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1328)))
	w = *(*float64)(unsafe.Add(a, uint32(c)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto C
	}
	ak = float64(0)
	if base.F64_gt(w, ak)|base.F64_lt(w, ak) != 1 {
		goto i
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
D:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto c
y:
	if k&255 == 0 {
		goto p
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	aG = Fn2518(m, b+544)
	a = m.M
	if aG == 0 {
		goto p
	}
	goto o
h:
	Fn274(m, l2, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aj
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1088)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = 0
	aN = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	if z == aN {
		goto q
	}
	if uint32(l1) < uint32(z) {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, _consts[14]))
	A = int32(uint32(l1) >> 5)
	B = aO + A&134217472 + A&224
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	bP = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if bO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bP^-1) == 0 {
		goto q
	}
E:
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(l1)>>9)))) = uint8(aQ)
q:
	aR = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1072)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = 0
	aS = 0
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	if C == aS {
		goto r
	}
	if uint32(l1) < uint32(C) {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, _consts[14]))
	D = int32(uint32(l1) >> 5)
	E = aT + D&134217472 + D&224
	bQ = *(*int64)(unsafe.Add(a, uint32(E)))
	bR = *(*int64)(unsafe.Add(a, uint32(E)+16))
	if bQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bR^-1) == 0 {
		goto r
	}
F:
	aU = *(*int32)(unsafe.Add(a, _consts[15]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l1)>>9)))) = uint8(aV)
r:
	aW = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+1056)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = 0
	aX = 0
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	if F == aX {
		goto s
	}
	if uint32(l1) < uint32(F) {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	G = int32(uint32(l1) >> 5)
	H = aY + G&134217472 + G&224
	bS = *(*int64)(unsafe.Add(a, uint32(H)))
	bT = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bT^-1) == 0 {
		goto s
	}
G:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(l1)>>9)))) = uint8(a0)
s:
	a1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+1312)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(c)+1304)) = 0
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bV
	goto D
i:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	Fn761(m, b+2672, l1, b+496, b+480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(R+-1) {
		goto H
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto g
	}
	goto h
C:
	if l&255 == 0 {
		goto i
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	aI = Fn2518(m, b+512)
	a = m.M
	if aI != 0 {
		goto g
	}
	goto i
H:
	if R == 0 {
		goto g
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	aK = Fn2518(m, b+464)
	a = m.M
	if aK == 0 {
		goto g
	}
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cR
	Fn2643(m, b+2672, b+144, 84880, 1175192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cS
	if 1 < uint64(u+-1) {
		goto I
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto b
	}
J:
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cW
	Fn2643(m, b+2672, b+112, 84880, 1175264)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cY
	I = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	J = 72
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[3]))))
	o = I * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(bu) <= uint32(f) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = f + K
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(f)>>4)))) = uint8(J)
	e = f
L:
	g = j + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	L = b + 96
	d = *(*float64)(unsafe.Add(a, uint32(L)))
	ab = *(*int64)(unsafe.Add(a, uint32(L)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto j
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto M
	}
	ad = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ad) {
		goto N
	}
	ae = ad
O:
	i = ae
t:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bA + e
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	if i == 0 {
		goto P
	}
	ag = i
Q:
	*(*int64)(unsafe.Add(a, uint32(Q+bz)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(e)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	Fn1654(m, l0, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
B:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1344)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+1336))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto R
	}
	aA = float64(0)
	if base.F64_gt(y, aA)|base.F64_lt(y, aA) == 1 {
		goto u
	}
k:
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	Fn2643(m, b+576, b, 73896, 1175408)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cN
S:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto c
A:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b5
	Fn2643(m, b+2672, b+416, 82912, 1174616)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = x
	if 1 < uint64(q+-1) {
		goto T
	}
	an = float64(0)
	if base.F64_gt(x, an)|base.F64_lt(x, an) != 1 {
		goto l
	}
e:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ci
	Fn2643(m, b+2672, b+320, 82912, 1174832)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cj
	if 1 < uint64(s+-1) {
		goto U
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+592))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto v
	}
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	Fn2643(m, b+2672, b+256, 95832, 1174976)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cs
	if 1 < uint64(t+-1) {
		goto V
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto w
	}
	goto d
l:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	Fn2643(m, b+592, b+384, 82944, 1174688)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(S+-1) {
		goto W
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto m
	}
	goto e
T:
	if q == 0 {
		goto l
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b7
	a6 = Fn2518(m, b+400)
	a = m.M
	if a6 != 0 {
		goto e
	}
	goto l
m:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	Fn2643(m, b+2672, b+352, 82960, 1174760)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	if 1 < uint64(r+-1) {
		goto X
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto e
	}
	goto f
W:
	if S == 0 {
		goto m
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	a8 = Fn2518(m, b+368)
	a = m.M
	if a8 != 0 {
		goto e
	}
	goto m
X:
	if r == 0 {
		goto f
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cg
	ba = Fn2518(m, b+336)
	a = m.M
	if ba == 0 {
		goto f
	}
	goto e
v:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	Fn2643(m, b+576, b+288, 82944, 1174904)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(T+-1) {
		goto Y
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+576))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto b
	}
	goto f
U:
	if s == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	bc = Fn2518(m, b+304)
	a = m.M
	if bc == 0 {
		goto b
	}
	goto v
Y:
	if T == 0 {
		goto b
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	be = Fn2518(m, b+272)
	a = m.M
	if be == 0 {
		goto b
	}
	goto f
w:
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	Fn2643(m, b+2672, b+224, 95832, 1175048)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	if base.I32_wrap_i64(U) != 72 {
		goto Z
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	bi = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(c2))))
	az = base.F64_convert_i32_u(bi)
aa:
	if base.F64_gt(az, float64(1)) == 0 {
		goto d
	}
ab:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cF
	Fn2643(m, b+2672, b+160, 95832, 1175120)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto c
V:
	if t == 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	bg = Fn2518(m, b+240)
	a = m.M
	if bg == 0 {
		goto d
	}
	goto w
ac:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	bk = Fn2637(m, b+192, b+176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		goto d
	}
	goto ab
Z:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	Fn1721(m, b+2672, b+208)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	V = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ay
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = W
	if V != W {
		goto ac
	}
	az = ay
	goto aa
u:
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn2643(m, b+2672, b+32, 84864, 1175336)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	bp = Fn2624(m, b+16, 95760, 2)
	a = m.M
	if bp != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 0
	goto S
R:
	if n&255 == 0 {
		goto k
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	bn = Fn2518(m, b+48)
	a = m.M
	if bn == 0 {
		goto k
	}
	goto u
I:
	if u == 0 {
		goto b
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cU
	bs = Fn2518(m, b+128)
	a = m.M
	if bs == 0 {
		goto b
	}
	goto J
K:
	bw = Fn2534(m, K, J)
	a = m.M
	e = bw
	goto L
j:
	i = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto t
M:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto j
	}
ad:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	P = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ae:
	i = base.I64_extend_i32_u(P) | -2212217395085312
	goto t
N:
	ae = 9221120237041090560
	goto O
x:
	bx = 0
	N = Fn2512(m, bx, 4)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	p = N + by
	af = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(p))) = base.F64_lt(d, float64(0))
	if uint64(af) < 4294967296 {
		goto af
	}
	O = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = O
	P = N
	goto ae
af:
	O = 1
	goto ag
P:
	ag = -2243003720663040
	goto Q
}
func Fn951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, b, aM, aN, aO, aP, D, E, w, p, aQ, aR, aS, aT, g, aU int32
	var q, F, G, aV, H, aW, I, J, aX, r, o, aY, K, aZ, L, N int32
	var a0, a1, O, P, a2, a3, a4, a5, Q, R, a6, a7, a8, a9, S, ba int32
	var T, bb, bc, bd, k, be, bf, c, U, x, bg, bh, bi, V, bj, bk int32
	var bl, bm, bn, bo, bp, W, bq, X, br, Y, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, l, bE, bF, d, Z, y, bG, bH, bI, aa int32
	var bJ, bK, bL, z, bM, ab, bN, ac, ad, bO, bP, bQ, n, bR, bS, e int32
	var ae, A, bT, bU, bV, af, bW, bX, bY, ag, bZ, ah, b0 int32
	var f, ai, aj, b1, b2, ak, al, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, am, an, cd, ce, cf, cg, ch, ci, cj, ck, ao, cl, cm, cn, co int64
	var cp, cq, cr, cs, ap, h, aq, ar, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, as, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, s, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, at, i, au, av, dp, dq, dr, ds, dt, aw, t, du int64
	var dv, dw, dx, dy, u, dz, dA, dB, dC, dD, dE, ax, dF, dG, dH, dI int64
	var dJ, dK, ay, j, az, aA, dL, dM, dN, dO, dP, v, dQ, dR, dS, dT int64
	var dU, dV int64
	var dW, aB, aC, aD, aE, aF, aG, dX, dY, aH, B, dZ, d0, d1, aI, aJ float64
	var d2, d3, d4, aK, C float64
	_, _ = bB, bC
	aL = m.G0
	b = aL - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aM-(b+1040)) < 131073 {
		goto j
	}
	Fn935(m, b+1040)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
j:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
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
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	w = D * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(aQ) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = p + E
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = 37
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(aS)
	g = p
w:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aU+g))) = aO
	q = g + 32
	F = 0
x:
	G = 0
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aV + q
	*(*uint8)(unsafe.Add(a, uint32(H+-16))) = uint8(G)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(H+-24))) = ai
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aW + q
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(I+-8))) = ai
	J = F + 2
	if 2 != J {
		q = q + 32
		F = J
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aX+g)+4)) = 2
	r = aP + g
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = dW
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(aj)
	o = base.I32_wrap_i64(aj)
	if uint32(o) < 3 {
		goto h
	}
	aY = 0
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	if K == aY {
		goto h
	}
	if uint32(g) < uint32(K) {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	L = int32(uint32(g) >> 5)
	N = aZ + L&134217472 + L&224
	b1 = *(*int64)(unsafe.Add(a, uint32(N)))
	b2 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(b2^-1) == 0 {
		goto h
	}
y:
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(g)>>9)))) = uint8(a1)
h:
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	ak = *(*int64)(unsafe.Add(a, _consts[35]))
	aC = *(*float64)(unsafe.Add(a, _consts[36]))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if al != 1 {
		goto z
	}
	if ak != 1 {
		goto c
	}
	if base.F64_ne(aB, aC) != 0 {
		goto c
	}
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ca
	Fn1152(m, b+1024, b+752, b+736)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
b:
	m.G0 = b + 3104
	return
a:
	return
v:
	aT = Fn2534(m, E, 37)
	a = m.M
	g = aT
	goto w
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 != 5 {
		goto A
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l3)))
	am = *(*int64)(unsafe.Add(a, _consts[37]))
	aE = *(*float64)(unsafe.Add(a, _consts[38]))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if an != 1 {
		goto B
	}
	if am != 1 {
		goto d
	}
	if base.F64_ne(aD, aE) != 0 {
		goto d
	}
l:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[39]))
	S = Fn2512(m, a8, 6)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	T = S + ba
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 24
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(S)
	goto b
z:
	O = base.I32_wrap_i64(ak)
	P = base.I32_wrap_i64(al)
	if P&-129 != 67 {
		goto C
	}
	if O&-129 == 67 {
		goto D
	}
C:
	if P != O {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aB) == base.I32_trunc_sat_f64_u(aC) {
		goto k
	}
	goto c
D:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b4
	a2 = 0
	b5 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b5
	b6 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b6
	a3 = Fn2625(m, b+784, b+768)
	a = m.M
	if a3 == a2 {
		goto c
	}
	goto k
d:
	c7 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c7
	c8 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	Fn1711(m, b+1008, b+336, b+320)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bz != 0 {
		goto m
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(dZ) != 0 {
		goto m
	}
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = de
	Fn1714(m, l0, b+16, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
A:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	Fn949(m, b+3088, b+720, b+704)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(ao+-1) {
		goto E
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto n
	}
o:
	if o != 33 {
		goto F
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cs
	k = b + 816
	be = 0
	bf = m.G0
	c = bf - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	dX = *(*float64)(unsafe.Add(a, uint32(b+640)))
	x = U + base.I32_trunc_sat_f64_u(dX)
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if bg == be {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bh != 0 {
		goto H
	}
G:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
e:
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	ct = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ct
	V = base.I32_wrap_i64(ar)
	if V == 33 {
		goto I
	}
	if V != 6 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665034322607079424
p:
	m.G0 = c + 48
	cw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cx
	bj = Fn2624(m, b+624, 64280, 8)
	a = m.M
	B = base.F64_convert_i32_s(bj)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = B
	if base.F64_eq(B, float64(0)) != 0 {
		goto q
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cz
	bk = Fn2624(m, b+608, 64160, 4)
	a = m.M
	if bk != 0 {
		goto L
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cB
	bl = Fn2624(m, b+592, 64168, 5)
	a = m.M
	if bl == 0 {
		goto M
	}
L:
	bm = Fn1350(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bm)
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	cC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	Fn1152(m, b+960, b+576, b+560)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	goto b
B:
	Q = base.I32_wrap_i64(am)
	R = base.I32_wrap_i64(an)
	if R&-129 != 67 {
		goto N
	}
	if Q&-129 == 67 {
		goto O
	}
N:
	if R != Q {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aD) == base.I32_trunc_sat_f64_u(aE) {
		goto l
	}
	goto d
O:
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	a6 = 0
	cf = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	a7 = Fn2625(m, b+368, b+352)
	a = m.M
	if a7 == a6 {
		goto d
	}
	goto l
n:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cq
	Fn1714(m, l0, b+672, b+656)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
E:
	if ao == 0 {
		goto o
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cm
	bc = Fn2518(m, b+688)
	a = m.M
	if bc == 0 {
		goto o
	}
	goto n
F:
	if o == 6 {
		goto P
	}
	aH = float64(0)
Q:
	B = aH
	goto K
H:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(U+bi)))
	if h == 0 {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq
		goto e
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
		goto e
	}
	if h&4398046511104 != 0 {
		Fn2513(m, c+32, h)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
J:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(k))) = 4665051914793123840
	goto p
I:
	cu = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cv
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 195
	dY = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dY))
	goto p
P:
	aH = float64(1)
	goto Q
q:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	Fn1152(m, b+1024, b+528, b+512)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cQ
	Fn945(m, b+912, b+496, b+480)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cS
	bu = Fn2624(m, b+464, 2424, 8)
	a = m.M
	if bu != 0 {
		goto r
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	bv = Fn2624(m, b+448, 2440, 7)
	a = m.M
	if bv != 0 {
		goto r
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cW
	bw = Fn2624(m, b+432, 64192, 4)
	a = m.M
	if bw == 0 {
		goto R
	}
r:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	cX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c0
	Fn1713(m, b+3088, b+416, b+400, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c2
S:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto b
M:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cI
	bp = Fn2624(m, b+544, 64184, 4)
	a = m.M
	if bp == 0 {
		goto q
	}
	W = 0
	bq = *(*int32)(unsafe.Add(a, _consts[39]))
	X = Fn2512(m, W, 6)
	a = m.M
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = X + br
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq + 26
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	goto b
R:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c4
	goto S
m:
	bB = 0
	df = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = df
	bC = 8
	dg = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	dl = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dl
	dm = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dj
	Fn1152(m, b+960, b+304, b+288)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if o != 33 {
		goto T
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = do
	l = b + 896
	bE = 0
	bF = m.G0
	d = bF - 48
	m.G0 = d
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = *(*float64)(unsafe.Add(a, uint32(b+272)))
	y = Z + base.I32_trunc_sat_f64_u(d0)
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if bG == bE {
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bH != 0 {
		goto V
	}
U:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = at
f:
	av = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = av
	dp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dp
	aa = base.I32_wrap_i64(av)
	if aa == 33 {
		goto W
	}
	if aa != 6 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
s:
	m.G0 = d + 48
	ds = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dt
	bJ = Fn2624(m, b+256, 64280, 8)
	a = m.M
	aJ = base.F64_convert_i32_s(bJ)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aJ
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	du = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	dw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	dy = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dy
	Fn1720(m, b+928, b+240, b+224, b+208, b+192)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	Fn1720(m, b+992, b+176, b+160, b+144, b+128)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = d2
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(r)+32)) = uint8(ax)
	z = base.I32_wrap_i64(ax)
	if uint32(z) < 3 {
		goto i
	}
	bM = 0
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	if ab == bM {
		goto i
	}
	if uint32(g) < uint32(ab) {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = int32(uint32(g) >> 5)
	ad = bN + ac&134217472 + ac&224
	dF = *(*int64)(unsafe.Add(a, uint32(ad)))
	dG = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if dF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(dG^-1) == 0 {
		goto i
	}
Z:
	bO = *(*int32)(unsafe.Add(a, _consts[15]))
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(g)>>9)))) = uint8(bP)
i:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	bQ = Fn2624(m, b+112, 64072, 8)
	a = m.M
	if bQ == 0 {
		goto t
	}
	if z != 33 {
		goto aa
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dK
	n = b + 848
	bR = 0
	bS = m.G0
	e = bS - 48
	m.G0 = e
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	d3 = *(*float64)(unsafe.Add(a, uint32(b+96)))
	A = ae + base.I32_trunc_sat_f64_u(d3)
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if bT == bR {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bU != 0 {
		goto ac
	}
ab:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ay
g:
	aA = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aA
	dL = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dL
	af = base.I32_wrap_i64(aA)
	if af == 33 {
		goto ad
	}
	if af != 6 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
u:
	m.G0 = e + 48
	dO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dP
	bW = Fn2624(m, b+80, 64280, 8)
	a = m.M
	C = base.F64_convert_i32_s(bW)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = C
	if base.F64_eq(C, float64(0)) != 0 {
		goto t
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[39]))
	ag = Fn2512(m, bX, 6)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + bZ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY + 25
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ag)
ag:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	goto b
T:
	if o == 6 {
		goto ah
	}
	aI = float64(0)
ai:
	aJ = aI
	goto Y
V:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(Z+bI)))
	if i == 0 {
		au = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = au
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = au
		goto f
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto f
	}
	if i&4398046511104 != 0 {
		Fn2513(m, d+32, i)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
X:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto s
W:
	dq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dr
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	d1 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d1))
	goto s
ah:
	aI = float64(1)
	goto ai
t:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dT
	Fn1713(m, b+1024, b+64, b+48, b+32)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ag
aa:
	if z == 6 {
		goto aj
	}
	aK = float64(0)
ak:
	C = aK
	goto af
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ae+bV)))
	if j == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = az
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = az
		goto g
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
		goto g
	}
	if j&4398046511104 != 0 {
		Fn2513(m, e+32, j)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
ae:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto u
ad:
	dM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dN
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	d4 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d4))
	goto u
aj:
	aK = float64(1)
	goto ak
}
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, N, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, O, p, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, q, P, bT, bU, bV int64
	var bW, bX, bY, bZ, Q, R, b0, b1, S, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, T, U, ce, cf int64
	var cg, b, E, V, ch, W, ci, X, cj, ck, r, s, Y, cl, t, u int32
	var j, Z, aa, k, F, ab, ac, G, ad, ae, af, H, cm, cn, co, v int32
	var ag, cp, w, x, l, ah, ai, n, I, aj, ak, J, al, am, an, y int32
	var cq, cr, cs, ao, ap, o, ct, cu, cv, cw, cx, cy, cz, aq, ar, K int32
	var z, cA, cB, cC, cD, A, cE, as, B, at, cF, cG, cH, cI int32
	var cJ, L, cK, C, h, c, cL, D, i, d, cM, e, au, cN float64
	f = 0
	cg = m.G0
	b = cg - 880
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E&-129 == 67 {
		goto b
	}
	if E < 6 {
		goto b
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = 0
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cJ) != V) == V {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	Fn1195(m, b+864, b+720, b+704)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if g == 1 {
		goto e
	}
	if base.I32_wrap_i64(g) != 6 {
		goto s
	}
	W = base.I32_trunc_sat_f64_u(L)
	if W != 62848 {
		X = W
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn1065(m, l0, b+96, b+80, b+64)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
f:
	m.G0 = b + 880
	return
b:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM&4294967167 == 67 {
		goto t
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN&4294967167 != 67 {
		goto u
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aT
t:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(cK)
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y != -1 {
		H = Y
		goto k
	}
	C = float64(0)
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(r+(cl-t)+-4)))
	if u < 0 {
		c = C
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto w
	}
	k = 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < F {
		goto x
	}
	if u < t {
		c = C
		goto c
	}
	h = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	G = base.I32_trunc_sat_f64_s(h)
y:
	if G < 0 {
		c = C
		goto c
	}
	ad = G
z:
	c = base.F64_convert_i32_u(ad)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto m
	}
	H = base.I32_trunc_sat_f64_s(c)
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU&4294967167 != 67 {
		goto A
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn == 6 {
		goto C
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a1&4294967167 != 67 {
		goto D
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a7
C:
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = r + base.I32_trunc_sat_f64_u(cL)
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag != -1 {
		y = ag
		goto n
	}
	D = float64(0)
	cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(r+(cp-w)+-4)))
	if x < 0 {
		d = D
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= l {
		goto F
	}
	n = 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < I {
		goto G
	}
	if x < w {
		d = D
		goto d
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(n)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto o
	}
	J = base.I32_trunc_sat_f64_s(i)
H:
	if J < 0 {
		d = D
		goto d
	}
	al = J
I:
	d = base.F64_convert_i32_u(al)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	y = base.I32_trunc_sat_f64_s(d)
n:
	if y != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	e = float64(0)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(e)
L:
	if o != -1 {
		goto M
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto f
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn1720(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto f
j:
	if g != 7 {
		goto e
	}
	if X == 0 {
		goto b
	}
	goto e
s:
	if g == 0 {
		goto b
	}
	X = base.I32_trunc_sat_f64_u(L)
	goto j
u:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aR
	Fn1013(m, b+864, b+688)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto v
w:
	if !(85 <= uint32(j)) {
		k = 2
		goto g
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto g
	}
	if j == 90 {
		goto N
	}
	Z = 8
O:
	if j == 89 {
		goto P
	}
	aa = Z
Q:
	k = aa
	goto g
N:
	Z = 4
	goto O
P:
	aa = 2
	goto Q
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto R
	}
	ab = 2147483647
S:
	if base.F64_ne(h, h) != 0 {
		goto T
	}
	ac = ab
U:
	G = ac
	goto y
x:
	if F*k+t <= u {
		ad = F
		goto z
	}
	c = C
	goto c
R:
	ab = -2147483648
	goto S
T:
	ac = 0
	goto U
m:
	if base.F64_lt(c, float64(0)) != 0 {
		goto V
	}
	ae = 2147483647
W:
	if base.F64_ne(c, c) != 0 {
		goto X
	}
	af = ae
Y:
	H = af
	goto k
V:
	ae = -2147483648
	goto W
X:
	af = 0
	goto Y
A:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	Fn1013(m, b+864, b+672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto B
D:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	Fn1013(m, b+864, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto E
F:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto Z
	}
	ah = 8
aa:
	if l == 89 {
		goto ab
	}
	ai = ah
ac:
	n = ai
	goto h
Z:
	ah = 4
	goto aa
ab:
	ai = 2
	goto ac
o:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ad
	}
	aj = 2147483647
ae:
	if base.F64_ne(i, i) != 0 {
		goto af
	}
	ak = aj
ag:
	J = ak
	goto H
G:
	if I*n+w <= x {
		al = I
		goto I
	}
	d = D
	goto d
ad:
	aj = -2147483648
	goto ae
af:
	ak = 0
	goto ag
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ah
	}
	am = 2147483647
ai:
	if base.F64_ne(d, d) != 0 {
		goto aj
	}
	an = am
ak:
	y = an
	goto n
ah:
	am = -2147483648
	goto ai
aj:
	an = 0
	goto ak
J:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cq != 195 {
		goto al
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	Fn1103(m, b+848, b+592, b+576, b+560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
am:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	cM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = cM
	goto K
al:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	Fn1137(m, b+848, b+640, b+624, b+608)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto am
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto an
	}
	ao = 2147483647
ao:
	if base.F64_ne(e, e) != 0 {
		goto ap
	}
	ap = ao
aq:
	o = ap
	goto L
an:
	ao = -2147483648
	goto ao
ap:
	ap = 0
	goto aq
M:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	au = base.F64_convert_i32_s(o)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = au
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ct != 195 {
		goto ar
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	Fn1593(m, b+832, b+496, b+480, b+464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
as:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = au
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = O
	if cw != 6 {
		goto at
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn2470(m, b+864, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if bK&4294967167 != 67 {
		goto au
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bM
i:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn1198(m, b+784, b+256, b+240)
	a = m.M
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(o + y)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_s(H)
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cG != 195 {
		goto av
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn1593(m, b+832, b+176, b+160, b+144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
r:
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = U
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn1198(m, l0, b+128, b+112)
	a = m.M
	goto f
ar:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn1142(m, b+832, b+544, b+528, b+512)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto as
at:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn1124(m, b+848, b+448, 36)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ne(cN, float64(0)) != 0 {
		goto aw
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	goto i
au:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn1013(m, b+736, b+272)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto i
aw:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[3]))))
	K = aq * 12
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(cA) <= uint32(z) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = z + ar
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	cC = 72
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(z)>>4)))) = uint8(cC)
	A = z
ay:
	cE = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	B = as + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	at = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, as+at, int32(0), int32(32))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(A)
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn1223(m, b+736, b+432, b+416, o, b+400, b+384, b+368)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto i
ax:
	cD = Fn2534(m, ar, 72)
	a = m.M
	A = cD
	goto ay
av:
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	Fn1142(m, b+832, b+224, b+208, b+192)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, A, x, f, X, Y, Z, aa, B, C, D, ab, ac, ad, l, ae int64
	var E, af, ag, ah, g, F, ai, aj, ak, G, al, am, an, ao, n, ap int64
	var aq, H, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, I, aM, aN, aO, aP, aQ, J, aR, aS int64
	var K, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, a6 int64
	var a7, a8, a9, ba, N, bb, bc, bd, be, o, O, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var p int64
	var bA, b, bB, y, bC, bD, bE, bF, q, r, bG, P, h, e, bH, bI int32
	var bJ, bK, Q, i, bL, bM, bN, R, bO, bP, bQ, bR, S, s, bS, bT int32
	var bU, bV, T, t, bW, U, z, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, k, u, b6, v, d, b7, b8, V, j, b9, ca, W, w float64
	_ = bK
	c = 0
	bA = m.G0
	b = bA - 992
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB != 0 {
		goto o
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l3))) = A
o:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto h
	}
	if x != 7 {
		goto p
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto h
	}
p:
	y = base.I32_wrap_i64(x)
	if uint32(y+-1) < 2 {
		goto i
	}
	if y == 195 {
		goto i
	}
	if y != 67 {
		goto q
	}
i:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Fn1396(m, b+768, b+656, b+640, b+624)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
r:
	B = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	Fn1153(m, b+976, b+608)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 6 {
		goto s
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = k
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	ab = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	ad = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	Fn1251(m, b+976, b+592, b+576)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+976))
	l = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if base.I32_wrap_i64(l) != 72 {
		goto c
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+952)))
	if ae != 72 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = base.I32_trunc_sat_f64_u(u)
	bG = *(*int32)(unsafe.Add(a, uint32(q+r)+12))
	if bG != 0 {
		goto c
	}
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	P = base.I32_trunc_sat_f64_u(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(P)
	v = base.F64_convert_i32_u(r)
	if base.F64_gt(k, float64(0)) == 0 {
		p = E
		w = v
		goto d
	}
	h = q + P
	e = 0
	d = float64(0)
t:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bH) <= uint32(e) {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bI) <= uint32(e) {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = *(*int64)(unsafe.Add(a, uint32(q+bJ+e<<3)))
	if af == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	bK = base.B2i32(-1 < e)
	if -1 < e {
		i = e
		goto u
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto v
	}
	Q = 0
w:
	i = Q
u:
	if 2147483646 < uint32(i) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bL) <= uint32(i) {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bM) <= uint32(i) {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(q+bN+i<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a1
	Fn2470(m, b+896, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if -1 < e {
		t = e
		goto z
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto A
	}
	T = 0
B:
	t = T
z:
	if 2147483646 < uint32(t) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(t)) != 0 {
		goto k
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn2609(m, r, t, b+208)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
b:
	U = e + 1
	if U < e {
		goto C
	}
	z = U
D:
	V = base.F64_convert_i32_s(z)
	if base.F64_gt(k, V) != 0 {
		e = z
		d = V
		goto t
	}
	p = 72
	w = v
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 992
	return
E:
	Fn2532(m, 42, 6960)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn2532(m, 42, 7032)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if base.F64_gt(k, float64(0)) == 0 {
		p = l
		w = u
		goto d
	}
	j = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = j
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	bb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = N
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	Fn1154(m, b+976, b+560, b+544)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(b9, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = j
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	if o == 0 {
		goto l
	}
	if o != 7 {
		goto H
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto l
	}
H:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	Fn1155(m, b+976, b+528, b+512)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = j
	if base.I32_wrap_i64(o) != 6 {
		goto E
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	Fn2470(m, b+784, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	Fn1156(m, b+976, b+416, b+400, b+384)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
G:
	W = base.F64_add(j, float64(1))
	if base.F64_lt(W, k) != 0 {
		j = W
		goto F
	}
	p = l
	w = u
	goto d
h:
	Fn2532(m, 42, 5200)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aa
	goto r
a:
	return
s:
	Fn2532(m, 42, 6928)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = J
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = d
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	al = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	an = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn1154(m, b+976, b+192, b+176)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_eq(b7, float64(0)) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = v
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n
	if n == 0 {
		goto m
	}
	if n != 7 {
		goto I
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto m
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn1152(m, b+976, b+160, b+144)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d
	if base.I32_wrap_i64(n) != 6 {
		goto J
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn2470(m, b+832, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if -1 < e {
		s = e
		goto K
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto L
	}
	S = 0
M:
	s = S
K:
	if 2147483646 < uint32(s) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto n
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn2609(m, r, s, b)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	goto b
v:
	Q = -1
	goto w
j:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	ai = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	ak = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	Fn1152(m, b+864, b+368, b+352)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto y
x:
	if g&4398046511104 != 0 {
		R = b + 976
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
J:
	Fn2532(m, 42, 6960)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2532(m, 42, 7032)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	S = -1
	goto M
n:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	aM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	Fn1157(m, b+816, b+48, b+32, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
A:
	T = -1
	goto B
k:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	Fn1157(m, b+880, b+256, b+240, b+224)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
C:
	z = 2147483647
	goto D
}
func Fn1261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, w, e, ab, ac, ad, ae, A, B, o, C, af, ag, ah, p int64
	var D, ai, q, aj, ak, E, al, am, an, ao, F, ap, aq, ar, G, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, H, r, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, aV int64
	var aW, I, aX, aY, aZ, J, a0, a1, a2, a3, a4, K, s, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, L, bg, bh, N, t, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, b, bu, x, bv, bw, bx, u, O, by, bz, bA, bB, bC, y, bD int32
	var bE, P, bF, bG, bH, bI, bJ, bK, bL, bM, Q, g, R, S, v, bN int32
	var bO, bP, T, h, bQ, bR, bS, U, bT, bU, bV, bW, bX int32
	var bY, i, bZ, V, W, j, k, X, Y, l, n, b0, Z, b1, c, b2 float64
	var aa float64
	d = 0
	bt = m.G0
	b = bt - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu != 0 {
		goto o
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto f
	}
	if w != 7 {
		goto p
	}
	bY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto f
	}
p:
	x = base.I32_wrap_i64(w)
	if uint32(x+-1) < 2 {
		goto g
	}
	if x == 195 {
		goto g
	}
	if x != 67 {
		goto q
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	Fn1396(m, b+800, b+672, b+656, b+640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	Fn1153(m, b+944, b+624)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx != 6 {
		goto s
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = u + base.I32_trunc_sat_f64_u(bZ)
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(by)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	C = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = af
	V = float64(0)
	bz = Fn2636(m, b+608, b+592)
	a = m.M
	if base.F64_ne(i, V) != 0 {
		goto t
	}
	if bz == -1 {
		goto u
	}
t:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bA)
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	D = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	bB = Fn2636(m, b+576, b+560)
	a = m.M
	if bB != -1 {
		l = V
		goto h
	}
	W = float64(0)
	q = 2
	j = W
	k = W
v:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = q
	if 1 < uint64(q+-1) {
		goto w
	}
	X = float64(0)
	y = base.F64_gt(k, X) | base.F64_lt(k, X) ^ 1
i:
	if base.F64_lt(j, i) == 0 {
		goto j
	}
	if y == 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	al = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	an = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn1154(m, b+944, b+48, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+952))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(Y, float64(0)) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = j
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn1155(m, l0, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
x:
	q = ao
	j = base.F64_add(j, float64(1))
	k = Y
	goto v
b:
	m.G0 = b + 960
	return
y:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	Q = base.I32_trunc_sat_f64_u(b1)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(Q)
	if base.F64_lt(l, i) == 0 {
		goto b
	}
	g = u + Q
	c = l
z:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	v = base.I32_trunc_sat_f64_s(c)
A:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bN) <= uint32(v) {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bO) <= uint32(v) {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int64)(unsafe.Add(a, uint32(u+bP+v<<3)))
	if aQ == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	h = base.I32_trunc_sat_f64_u(c)
B:
	if 2147483646 < uint32(h) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bQ) <= uint32(h) {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bR) <= uint32(h) {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int64)(unsafe.Add(a, uint32(u+bS+h<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
D:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = t
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	Fn2471(m, b+944, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
n:
	aa = base.F64_add(c, float64(1))
	if base.F64_lt(aa, i) != 0 {
		c = aa
		goto z
	}
	goto b
E:
	Fn2532(m, 42, 39128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2532(m, 42, 39128)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2532(m, 42, 39096)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2532(m, 42, 5200)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	goto r
a:
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if P == 72 {
		goto y
	}
	if base.F64_lt(l, i) == 0 {
		goto b
	}
	n = l
F:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = n
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = au
	Fn1154(m, b+944, b+528, b+512)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = n
	if base.B2i32(P|128 == 195) == 0 {
		goto H
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	Fn1117(m, b+832, b+496, b+480)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
I:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = n
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn2471(m, b+944, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
G:
	Z = base.F64_add(n, float64(1))
	if base.F64_lt(Z, i) != 0 {
		n = Z
		goto F
	}
	goto b
J:
	if base.F64_eq(k, float64(0)) != 0 {
		goto E
	}
	l = j
	goto h
w:
	if base.B2i32(q == 0) != 0 {
		y = 1
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	bC = Fn2518(m, b+544)
	a = m.M
	y = base.B2i32(bC == 0)
	goto i
j:
	goto J
H:
	az = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn1152(m, b+944, b+464, b+448)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aE
	goto I
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto K
	}
	R = 2147483647
L:
	if base.F64_ne(c, c) != 0 {
		goto M
	}
	S = R
N:
	v = S
	goto A
K:
	R = -2147483648
	goto L
M:
	S = 0
	goto N
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = c
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	aX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	Fn1154(m, b+944, b+208, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_eq(b2, float64(0)) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = c
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	Fn1152(m, b+832, b+176, b+160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	bb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn2471(m, b+944, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto n
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	T = 0
P:
	h = T
	goto B
O:
	T = -1
	goto P
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn1152(m, b+848, b+336, b+320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto D
C:
	if f&4398046511104 != 0 {
		U = b + 944
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, K, e, aP, aQ, aR, aS, aT, Z, aU, aV, aW, aX, f, aa, L int64
	var N, aY, aZ, ab, a0, a1, ac, ad, a2, a3, g, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, ae int64
	var bo, bp, bq, br, af, O, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, h, ah, ai, aj int64
	var i, ak, al, am, bN, bO, bP, bQ, bR, bS int64
	var bT, b, P, Q, bU, t, bV, bW, u, j, v, o, w, an, x, y int32
	var ao, bX, ap, aq, R, z, bY, bZ, b0, b1, k, ar, as, A, at, S int32
	var B, au, C, D, av, b2, aw, ax, T, E, b3, b4, b5, b6, l, ay int32
	var az, F, aA, U, aB, d, G, V, b7, b8, b9, aC, ca, cb, cc, cd int32
	var ce, aD, p, cf, cg, ch, aE, ci, cj, ck, cl, W, cm, aF, H, cn int32
	var aG, aH, I, aI, co, n, aJ, cp, cq, cr, cs, X, Y, q, J, ct int32
	var cu, cv, aK, cw, cx, cy, aL, cz, aM int32
	var cA, cB, cC, cD, cE, cF, aN, aO, s, cG, r float64
	_ = cm
	c = 0
	bT = m.G0
	b = bT - 704
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P&-129 == 67 {
		goto d
	}
	if P < 6 {
		goto d
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cA) == 0) != 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto p
	}
	if K != 7 {
		goto A
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cB) == 0 {
		goto p
	}
A:
	Q = base.I32_wrap_i64(K)
	if uint32(Q+-1) < 2 {
		goto q
	}
	if Q == 195 {
		goto q
	}
	if Q != 67 {
		goto B
	}
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	Fn1396(m, b+496, b+448, b+432, b+416)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
C:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aT
	Z = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	t = base.I32_wrap_i64(Z)
	if t&-129 == 67 {
		goto e
	}
	if t < 6 {
		goto e
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cC) == 0) != 0 {
		goto e
	}
	if t != 33 {
		goto D
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	Fn1039(m, b+688, b+384)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
E:
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+688))
	v = j + base.I32_trunc_sat_f64_u(cD)
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	if u < o {
		goto F
	}
	w = u
G:
	an = 4
	if an < w {
		goto H
	}
	x = an
I:
	if 16777217 <= w {
		goto J
	}
	y = x << 3
	ao = y + 16
	if uint32(ao) < 8193 {
		goto K
	}
	bX = Fn2534(m, ao, 72)
	a = m.M
	k = bX
r:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	A = as + k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	at = k + 16
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(A))) = u
	if y == ar {
		goto L
	}
	base.MemoryFill(m, as+at, int32(0), y)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(k)
	S = 0
	if S < o {
		goto M
	}
	B = S
N:
	au = 4
	if au < B {
		goto O
	}
	C = au
P:
	if 16777217 <= B {
		goto Q
	}
	D = C << 3
	av = D + 16
	if uint32(av) < 8193 {
		goto R
	}
	b2 = Fn2534(m, av, 72)
	a = m.M
	l = b2
s:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	F = az + l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	aA = l + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(F))) = S
	if D == ay {
		goto S
	}
	base.MemoryFill(m, az+aA, int32(0), D)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(l)
	if o < 1 {
		goto f
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+656))
	U = j + base.I32_trunc_sat_f64_u(cE)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+664))
	d = u
	G = 0
	V = j
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b7) <= uint32(G) {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(b8) <= uint32(G) {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(V+b9)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	Fn1172(m, b+576, b+368, b+352)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if cb != 0 {
		goto V
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(cF) == 0 {
		n = d
		goto b
	}
V:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a1
	ac = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	Fn1170(m, b+592, b+336, b+320, -2091850227)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(ad+-1) {
		goto W
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto t
	}
	n = d
b:
	aJ = G + 1
	if o == aJ {
		goto X
	}
	d = n
	G = aJ
	V = V + 8
	goto T
f:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	m.G0 = b + 704
	return
X:
	if n < 1 {
		goto f
	}
	X = j + l
	Y = j + k
	q = 0
	J = j
Y:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(ct) <= uint32(q) {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(cu) <= uint32(q) {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(J+cv)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(cw) <= uint32(q) {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(cx) <= uint32(q) {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i = *(*int64)(unsafe.Add(a, uint32(J+cy)))
	if i == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(i) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
l:
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn1171(m, b+688, b+32, b+16, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aM = q + 1
	if n != aM {
		q = aM
		J = J + 8
		goto Y
	}
	goto f
d:
	Fn2532(m, 42, 31664)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2532(m, 42, 5200)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aS
	goto C
a:
	return
e:
	Fn2532(m, 42, 31696)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	Fn1177(m, b+688, b+400, 3)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto E
F:
	w = o
	goto G
H:
	x = w
	goto I
J:
	Fn2602(m, base.I64_extend_i32_u(x))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+23)>>3))+uint32(_consts[51]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[3]))))
	R = ap * 12
	z = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if !(uint32(bY) <= uint32(z)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = z + aq
		bZ = *(*int32)(unsafe.Add(a, _consts[6]))
		b0 = 72
		*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(z)>>4)))) = uint8(b0)
		k = z
		goto r
	}
	b1 = Fn2534(m, aq, 72)
	a = m.M
	k = b1
	goto r
M:
	B = o
	goto N
O:
	C = B
	goto P
Q:
	Fn2602(m, base.I64_extend_i32_u(C))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+23)>>3))+uint32(_consts[51]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[3]))))
	T = aw * 12
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4])))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	if !(uint32(b3) <= uint32(E)) {
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))) = E + ax
		b4 = *(*int32)(unsafe.Add(a, _consts[6]))
		b5 = 72
		*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(E)>>4)))) = uint8(b5)
		l = E
		goto s
	}
	b6 = Fn2534(m, ax, 72)
	a = m.M
	l = b6
	goto s
ab:
	Fn2532(m, 42, 31728)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	goto h
U:
	if f&4398046511104 != 0 {
		aC = b + 688
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
m:
	goto ab
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if ce != 1 {
		goto ac
	}
	switch aB + -67 {
	case 0:
		goto u
	case 1, 2, 3, 4:
		goto ad
	case 5:
		goto ae
	default:
	}
	if aB == 195 {
		goto u
	}
ad:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	Fn1152(m, b+688, b+192, b+176)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
n:
	af = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	O = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	W = base.I32_wrap_i64(O)
	if W&-129 == 67 {
		goto m
	}
	if W < 6 {
		goto m
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cG) == 0) != 0 {
		goto m
	}
	r = base.F64_convert_i32_s(d)
	cm = base.B2i32(-1 < d)
	if -1 < d {
		H = d
		goto af
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto ag
	}
	aF = 0
ah:
	H = aF
af:
	if 2147483646 < uint32(H) {
		goto v
	}
	if base.F64_ne(r, base.F64_convert_i32_u(H)) != 0 {
		goto v
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	Fn2609(m, k, H, b+112)
	a = m.M
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = r
	aG = d + 1
	if -1 < d {
		I = d
		goto aj
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto ak
	}
	aH = 0
al:
	I = aH
aj:
	if aG < d {
		goto am
	}
	aI = aG
an:
	if 2147483646 < uint32(I) {
		goto w
	}
	if base.F64_ne(r, base.F64_convert_i32_u(I)) != 0 {
		goto w
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	Fn2609(m, l, I, b+48)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
ao:
	n = aI
	goto b
W:
	if ad == 0 {
		n = d
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	cd = Fn2518(m, b+304)
	a = m.M
	if cd == 0 {
		n = d
		goto b
	}
	goto t
x:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	goto n
c:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	goto x
o:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	goto c
u:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bn
	Fn1117(m, b+544, b+256, b+240)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto n
ac:
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn1152(m, b+688, b+288, b+272)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	goto n
ae:
	s = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto y
	}
	p = base.I32_trunc_sat_f64_u(s)
ap:
	if 2147483646 < uint32(p) {
		goto z
	}
	if base.F64_ne(s, base.F64_convert_i32_u(p)) != 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cf) <= uint32(p) {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cg) <= uint32(p) {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+ch+p<<3)))
	if g == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(g) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	goto c
y:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ar
	}
	aD = 0
as:
	p = aD
	goto ap
ar:
	aD = -1
	goto as
z:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	Fn1152(m, b+528, b+224, b+208)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto x
aq:
	if g&4398046511104 != 0 {
		aE = b + 688
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
ag:
	aF = -1
	goto ah
v:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	Fn1157(m, b+688, b+160, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto ai
ak:
	aH = -1
	goto al
am:
	aI = 2147483647
	goto an
w:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	Fn1157(m, b+688, b+96, b+80, b+64)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	goto ao
i:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ah
	goto j
Z:
	if h&4398046511104 != 0 {
		aK = b + 688
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
k:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	goto l
aa:
	if i&4398046511104 != 0 {
		aL = b + 688
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto l
}
func Fn1372(m *base.Module) int32 {
	b := m.M
	var aL, a, g, aM, h, i, j, e, d, aN, aO, aP, c, f, k, l int32
	var n, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, o int32
	var p, q, r, s, t, bd, u, v, w, x, be, bf, y, z, A, B int64
	var bg, bh, C, D, E, F, bi, bj, G, H, I, J, bk, bl, K, L int64
	var N, O, bm, bn, P, Q, R, S, bo, bp, T, U, V, W, bq, br int64
	var X, Y, Z, aa, bs, bt, ab, ac, ad, ae, bu, bv, af, ag, ah, ai int64
	var bw, bx, aj, ak, al, am, by, bz, an, ao, ap, aq, bA, bB, ar, as int64
	var at, au, bC, bD, av, aw, ax, ay, bE, bF, az, aA, aB, aC, bG, bH int64
	var aD, aE, bI, bJ, bK, bL, aF, aG, aH, aI, bM, bN, aJ, aK, bO, bP int64
	var bQ, bR int64
	_ = a9
	aL = m.G0
	a = aL - 1536
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[52]))
	if g != 0 {
		o = g
		goto b
	}
	aM = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	aN = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if uint32(aN) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4]))) = d + j
	aO = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(aO+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = aM + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474980380672
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[52])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(c)
	p = 4676227350977839104
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = p
	q = 4678906860814729216
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = t
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = q
	Fn1343(m, a+1472, a+896, a+880, a+864, 10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	u = 4676228450489466880
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = v
	w = 4678907960326356992
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = x
	be = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bf
	Fn1343(m, a+1472, a+848, a+832, a+816, 10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	y = 4676230649512722432
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = z
	A = 4678916756419379200
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = B
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bh
	Fn1343(m, a+1472, a+800, a+784, a+768, 10)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = 4676232848535977984
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = D
	E = 4678914557396123648
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = F
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bj
	Fn1343(m, a+1472, a+752, a+736, a+720, 10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	G = 4676235047559233536
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = H
	I = 4678912358372868096
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = J
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bl
	Fn1343(m, a+1472, a+704, a+688, a+672, 10)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	K = 4676237246582489088
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = L
	N = 4678903562279845888
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = O
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bn
	Fn1343(m, a+1472, a+656, a+640, a+624, 10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	P = 4676150385163894784
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Q
	R = 4678905761303101440
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = S
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bp
	Fn1343(m, a+1472, a+608, a+592, a+576, 10)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = 4676152584187150336
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = U
	V = 4678904661791473664
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = W
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = br
	Fn1343(m, a+1472, a+560, a+544, a+528, 10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	X = 4676239445605744640
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Y
	Z = 4678913457884495872
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aa
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bt
	Fn1343(m, a+1472, a+512, a+496, a+480, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ab = 4676145987117383680
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ac
	ad = 4678910159349612544
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ae
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bv
	Fn1343(m, a+1472, a+464, a+448, a+432, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = 4676241644629000192
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ag
	ah = 4678917855931006976
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ai
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bx
	Fn1343(m, a+1472, a+416, a+400, a+384, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = 4676154783210405888
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ak
	al = 4678902462768218112
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	by = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bz
	Fn1343(m, a+1472, a+368, a+352, a+336, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	an = 4676242744140627968
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ao
	ap = 4678909059837984768
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aq
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bB
	Fn1343(m, a+1472, a+320, a+304, a+288, 10)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ar = 4676244943163883520
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = as
	at = 4678911258861240320
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = au
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bD
	Fn1343(m, a+1472, a+272, a+256, a+240, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	av = 4657548847445180416
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aw
	ax = 4678915656907751424
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ay
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bF
	Fn1343(m, a+1472, a+224, a+208, a+192, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	az = 4657584031817269248
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aA
	aB = 4678918955442634752
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aC
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bH
	Fn1343(m, a+1472, a+176, a+160, a+144, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aD = 4678900263744962560
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aD
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aE
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bJ
	bK = *(*int64)(unsafe.Add(b, _consts[54]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bK
	bL = *(*int64)(unsafe.Add(b, _consts[55]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bL
	Fn1343(m, a+1472, a+128, a+112, a+96, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aF = 4676247142187139072
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aG
	aH = 4678901363256590336
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aI
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bN
	Fn1343(m, a+1472, a+80, a+64, a+48, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 4625196817309499392
	a8 = *(*int32)(unsafe.Add(b, _consts[56]))
	if a8 != 0 {
		goto g
	}
	a9 = Fn1371(m)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
g:
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aJ
	aK = 4678159192907841536
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aK
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bR
	*(*int64)(unsafe.Add(b, uint32(a))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aJ
	Fn1343(m, a+1472, a+32, a+16, a, 10)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(b, _consts[52]))
	o = bc
b:
	m.G0 = a + 1536
	return o
c:
	aP = Fn2534(m, j, i)
	b = m.M
	c = aP
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, z, e, A, B, C, D, E, aI, aJ, aK, aL, F, aM, aN, G int64
	var H, aO, aP, I, J, K, L, aQ, aR, aS, aT, j, k, aU, aV, N int64
	var O, l, aW, P, Q, aX, R, aY, S, T, U, aZ, n, V, a0, a1 int64
	var a2, W, X, Y, a3, Z, a4, a5, a6, a7, a8, a9, ba, aa, f, ab int64
	var ac, ad, ae, af, bb, bc, bd, be, ag, ah, bf, bg, bh, bi, ai, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, aj int64
	var bB, b, i, c, t, u, bC, bD, bE, ak, bF, bG, bH, v, bI, bJ int32
	var al, am, an, ao, ap, bK, aq, ar, w, o, bL, bM, bN, bO, p, bP int32
	var bQ, q, as, at, au, bR, bS, bT, bU, x, y, bV, bW, bX, av, bY int32
	var bZ, aw, ax, r, b0, b1, ay, az, aA, b2 int32
	var aB, aC, aD, aE, s, b3, b4, b5, b6, aF, b7, aG, aH, h, b8, b9 float64
	var g float64
	d = 0
	bB = m.G0
	b = bB - 832
	m.G0 = b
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(t)
	switch t + -67 {
	case 0:
		goto e
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto o
	default:
	}
	if t == 195 {
		goto e
	}
n:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	aI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	Fn1152(m, b+816, b+512, b+496)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(H+-1) {
		goto p
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto d
	}
g:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 832
	return
e:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	aM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	Fn1117(m, b+768, b+544, b+528)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
o:
	u = i + base.I32_trunc_sat_f64_u(aB)
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if bC == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bD != 0 {
		goto r
	}
q:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
b:
	B = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	goto f
r:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+bE)))
	if e == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = A
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		ak = b + 816
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
a:
	return
d:
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aE
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(v)
	if v == 72 {
		goto s
	}
	if v == 0 {
		goto t
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	L = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	Fn1157(m, b+816, b+448, b+432, b+416)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
u:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	s = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = s
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aV
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = O
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	al = Fn2638(m, b+400, b+384)
	a = m.M
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	Q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aX
	am = Fn2638(m, b+368, b+352)
	a = m.M
	if am == 2 {
		goto v
	}
	an = am
w:
	if al == 2 {
		goto x
	}
	ao = al
y:
	if an|ao == 0 {
		goto z
	}
	ap = b + 768
	bK = 2
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[3]))))
	w = aq * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(bL) <= uint32(o) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = o + ar
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(o)>>4)))) = uint8(bN)
	p = o
B:
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_convert_i32_u(p)
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	q = bQ + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bK)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	as = p + 16
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto C
	}
	au = at
D:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = au
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(b5))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = s
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b6
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	bR = Fn2638(m, b+336, b+320)
	a = m.M
	if bR&-3 != 0 {
		goto E
	}
	aF = float64(39544)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aF
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	V = 4675669898582556672
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a2
	Fn1173(m, b+816, b+304, b+288, b+272, 1807609438)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = s
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a3
	bT = Fn2638(m, b+256, b+240)
	a = m.M
	if bT&-3 != 0 {
		goto G
	}
	aG = float64(39576)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aG
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	Fn1157(m, b+704, b+224, b+208, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ba
z:
	aH = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aH
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(x)
	switch x + -67 {
	case 0:
		goto h
	case 1, 2, 3, 4:
		goto I
	case 5:
		goto J
	default:
	}
	if x == 195 {
		goto h
	}
I:
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	bb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn1152(m, b+816, b+144, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = be
i:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 72
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	h = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aw = base.I32_trunc_sat_f64_u(b8)
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(aw)
	if ai != 1 {
		goto K
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto j
	}
	r = base.I32_trunc_sat_f64_u(h)
L:
	if 2147483646 < uint32(r) {
		goto k
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto k
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	Fn2609(m, aw, r, b+16)
	a = m.M
l:
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	b9 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b9
	by = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = by
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto m
	}
	aA = base.I32_trunc_sat_f64_s(g)
M:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn1486(m, b+816, b, aA)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto g
p:
	if H == 0 {
		goto d
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
	bH = Fn2518(m, b+480)
	a = m.M
	if bH != 0 {
		goto g
	}
	goto d
t:
	Fn2532(m, 42, 42936)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	k = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	Fn2609(m, base.I32_trunc_sat_f64_u(aE), 0, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	goto u
v:
	an = 0
	goto w
x:
	ao = 0
	goto y
A:
	bO = Fn2534(m, ar, 7)
	a = m.M
	p = bO
	goto B
C:
	au = as
	goto D
E:
	aF = float64(39528)
	goto F
G:
	aG = float64(4392)
	goto H
h:
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn1117(m, b+816, b+176, b+160)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bi
	goto i
J:
	y = i + base.I32_trunc_sat_f64_u(aH)
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bV) < 2 {
		goto N
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 < uint32(bW) {
		goto O
	}
N:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
c:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	goto i
O:
	bX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+bX)+8))
	if f == 0 {
		ab = 0
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = ab
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		av = b + 816
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
K:
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	Fn1157(m, b+816, b+112, b+96, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto l
j:
	if base.F64_gt(h, float64(0)) != 0 {
		goto P
	}
	ax = 0
Q:
	r = ax
	goto L
P:
	ax = -1
	goto Q
k:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	Fn1157(m, b+752, b+64, b+48, b+32)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto l
m:
	if base.F64_lt(g, float64(0)) != 0 {
		goto R
	}
	ay = 2147483647
S:
	if base.F64_ne(g, g) != 0 {
		goto T
	}
	az = ay
U:
	aA = az
	goto M
R:
	ay = -2147483648
	goto S
T:
	az = 0
	goto U
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c8, c, b, e, a9, ba, A, bb, bc, bd, ae, be, w, af, bf, bg int32
	var bh, bi, bj, ag, B, ah, bk, bl, bm, bn, ai, P, C, bo, bp, bq int32
	var aj, ak, br, bs, bt, bu, bv, al, Q, bw, bx, c9, by, R, am, da int32
	var bz, an, bA, bB, D, bC, bD, S, bE, d, db, dc, bF, dd, de, df int32
	var bG, dg, bH, dh, ao, bI, ap, bJ, bK, bL, di, bM, bN, T, aq, bO int32
	var dj, ar, dk, dl, dm, dn, do, bP, bQ, bR, bS, bT, bU, bV, k, r int32
	var h, as, at, bW, bX, bY, j, s, U, V, dp, t, x, dq, W, E int32
	var bZ, au, b0, dr, ds, b1, b2, av, b3, dt, aw, F, b4, ax, du, dv int32
	var dw, dx, dy, dz, dA, b5, b6, dB, l, X, b7, ay, az, dC, dD, dE int32
	var dF, dG, dH, b8, b9, ca, dI, dJ, f, dK, cb, dL, cc, cd, dM, ce int32
	var cf, cg, ch, ci, cj, y, dN, dO, G, Y, ck, cl, aA, dP, cm, dQ int32
	var cn, co, cp, cq, aB, H, u, Z, aC, I, aa, aD, aE, ab, cr, dR int32
	var dS, dT, dU, dV, cs, ct, dW, cu, dX, dY, cv, z, J, dZ, aF, cw int32
	var d0, cx, cy, d1, d2, cz, cA, cB, ac, aG, v, ad, cC, aH, aI, d3 int32
	var d4, d5, d6, d7, d8, cD, cE, cF, d9, ea, g, eb, cG, ec, cH, cI int32
	var ed, ee, ef, n, o, aJ, aK, aL, eg, eh, aM, aN, aO, ei, ej, aP int32
	var aQ, aR, ek, el, aS, aT, aU, em, en, aV, aW, aX, eo, ep, aY, aZ int32
	var a0, eq, er, a1, a2, a3, es, et, a4, a5, a6, eu, ev, ew, p, i int32
	var q, cJ, cK, cL, cM, ex, cN, cO, cP, cQ, ey, cR, cS, cT, cU, cV int32
	var cW, K, cX, cY int32
	var ez, eA, L, eB, eC, cZ, c0, eD, eE, eF, eG, N, c1, eH, eI, eJ int64
	var eK, a7, c2, c3, eL, eM, eN, eO, O, c4, eP, eQ, eR, eS, eT, eU int64
	var eV, c5, eW int64
	var eX, eY, eZ, a8, e0, e1, e2, c6, e3, e4, e5, c7, e6, e7, e8 float64
	_ = dm
	c8 = m.G0
	c = c8 - 128
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	e = b + l3
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a9 != 0 {
		d = a9
		goto C
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eA
	ba = c + 96
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = A + l3
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if bc != 0 {
		bE = bc
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bd == 5 {
		S = 0
		goto q
	}
	eX = *(*float64)(unsafe.Add(a, uint32(ba)))
	ae = base.I32_trunc_sat_f64_u(eX)
	be = 2147483647
	if uint32(ae) < uint32(be) {
		goto E
	}
	w = be
F:
	af = *(*int32)(unsafe.Add(a, uint32(A+ae)))
	if bd != 67 {
		goto G
	}
	bf = 1
	bg = af << (uint(bf) % 32)
	if bf <= bg {
		goto H
	}
	D = 374761393
g:
	bC = (int32(uint32(D)>>15) ^ D) * -2048144777
	bD = (int32(uint32(bC)>>13) ^ bC) * -1028477379
	S = int32(uint32(bD)>>16) ^ bD
q:
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = S
	bE = S
D:
	d = bE
C:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch db + -6 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eV
	Fn1299(m, l0, c+16, c, d, l3)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto r
	}
a:
	m.G0 = c + 128
	return
E:
	w = ae
	goto F
G:
	al = w + af
	if af < 4 {
		R = w
		am = 374761393
		goto K
	}
	Q = w
	bw = 374761393
L:
	bx = Q + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(A+4+Q)))
	by = base.I32_rotl(c9*-1028477379+bw, int32(17)) * 668265263
	if Q+8 <= al {
		Q = bx
		bw = by
		goto L
	}
	R = bx
	am = by
K:
	if al == R {
		an = am
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(A+R)+4))
	bz = -1
	an = base.I32_rotl(da&int32(int64(bz<<(uint((al-R)<<3)%32))^int64(bz))*-1028477379+am, int32(17)) * 668265263
M:
	bA = (int32(uint32(an)>>15) ^ an) * -2048144777
	bB = (int32(uint32(bA)>>13) ^ bA) * -1028477379
	S = int32(uint32(bB)>>16) ^ bB
	goto q
H:
	bh = w + bg
	bi = 0
	bj = bi
	ag = bi
	B = w + 2
	ah = 374761393
N:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+B+2))))
	bl = int32(int64(bk&255<<(uint(ag)%32)) | int64(bj))
	bm = ag + 8
	if bm != 32 {
		ai = bl
		P = bm
		C = ah
		goto O
	}
	bn = 0
	ai = bn
	P = bn
	C = base.I32_rotl(bl*-1028477379+ah, int32(17)) * 668265263
O:
	bo = int32(uint32(bk) >> 8)
	if bo == 0 {
		aj = ai
		ak = P
		goto P
	}
	bp = int32(int64(bo<<(uint(P)%32)) | int64(ai))
	bq = P + 8
	if bq == 32 {
		goto Q
	}
	aj = bp
	ak = bq
P:
	if bh <= B {
		goto R
	}
	bt = aj
	bu = ak
	bv = C
S:
	bj = bt
	ag = bu
	B = B + 2
	ah = bv
	goto N
R:
	if ak == 0 {
		D = C
		goto g
	}
	D = base.I32_rotl(aj*-1028477379+C, int32(17)) * 668265263
	goto g
Q:
	br = base.I32_rotl(bp*-1028477379+C, int32(17)) * 668265263
	bs = 0
	if B < bh {
		bt = bs
		bu = bs
		bv = br
		goto S
	}
	D = br
	goto g
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if cJ != base.I32_trunc_sat_f64_u(e7) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = i | h<<16
	cK = c + 112
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[57]))
	if cM == cL {
		goto U
	}
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = cM
	cS = ex
V:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(cK))) = c5
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = c5
	cT = 15
	cU = d ^ j<<(uint(cT)%32)
	cV = (int32(uint32(cU)>>(uint(cT)%32)) ^ cU) * -2048144777
	cW = (int32(uint32(cV)>>13) ^ cV) * -1028477379
	K = cS + cR + (int32(uint32(cW)>>16)^cW)&4095*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = -3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(K))) = j
T:
	cX = b + as
	cY = i << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(cX+i+cY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eW
	e8 = *(*float64)(unsafe.Add(a, uint32(cX+cY+p&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e8
	goto a
s:
	if k == 0 {
		goto b
	}
	r = b + k
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bU != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)))
	if int32(uint32(at)>>16) != h {
		goto t
	}
	bW = b + as
	bX = at & 65535
	bY = bX << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	e1 = *(*float64)(unsafe.Add(a, uint32(bW+bY+at&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e1
	goto a
J:
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = base.I32_trunc_sat_f64_u(e0)
	bS = 2147483647
	if uint32(bR) < uint32(bS) {
		goto W
	}
	bT = bS
X:
	bU = 1
	bV = 0
	k = bT
	goto s
I:
	dc = 0
	bF = *(*int32)(unsafe.Add(a, _consts[58]))
	if bF == dc {
		goto b
	}
	dd = 0
	de = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if de&64 == dd {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+bF)))
	if df == 0 {
		goto b
	}
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, _consts[60]))
	if bG != 0 {
		bH = bG
		goto Y
	}
	Fn1253(m, c+112)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[60]))
	bH = dg
Y:
	dh = *(*int32)(unsafe.Add(a, _consts[61]))
	ao = base.I32_trunc_sat_f64_u(eY)
	bI = 2147483647
	if uint32(ao) < uint32(bI) {
		goto Z
	}
	ap = bI
aa:
	bJ = (int32(uint32(ap)>>16) ^ ap) * 2146121005
	bK = (dh + -1) & (int32(uint32(bJ)>>15) ^ bJ ^ 6)
	bL = *(*int32)(unsafe.Add(a, uint32(b+bH+bK<<2)))
	if bL == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[58]))
	bM = bL
	bN = bK
	T = di
ab:
	aq = b + T + bM<<4
	L = *(*int64)(unsafe.Add(a, uint32(aq+-8)))
	if 18444492273895866367 < uint64(L) {
		goto ac
	}
	a8 = base.F64_reinterpret_i64(L)
	ar = T
u:
	if base.I32_trunc_sat_f64_u(a8) != ao {
		goto v
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	if dk&255 != 6 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bU = 0
	bV = 65536
	k = dl
	goto s
Z:
	ap = ao
	goto aa
ac:
	if L&4398046511104 != 0 {
		bO = c + 112
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		dj = *(*int32)(unsafe.Add(a, _consts[58]))
		eZ = *(*float64)(unsafe.Add(a, uint32(c)+112))
		a8 = eZ
		ar = dj
		goto u
	}
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	ar = T
	goto u
v:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[60]))
	do = *(*int32)(unsafe.Add(a, _consts[61]))
	bP = (do + -1) & (bN + 1)
	bQ = *(*int32)(unsafe.Add(a, uint32(b+dn+bP<<2)))
	if bQ != 0 {
		bM = bQ
		bN = bP
		T = ar
		goto ab
	}
	goto b
W:
	bT = bR
	goto X
t:
	j = bV | h
	s = l3 + 32
	U = s
ad:
	V = b + U
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if dp == j {
		goto ae
	}
	if !(l3+48 <= U) {
		U = U + 16
		goto ad
	}
d:
	dM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[57]))
	if ce == dM {
		goto f
	}
	cf = 15
	cg = j<<(uint(cf)%32) ^ d
	ch = (int32(uint32(cg)>>(uint(cf)%32)) ^ cg) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = ce + (int32(uint32(ci)>>16)^ci)&4095*20
	y = b + cj
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN != j {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if dO != base.I32_trunc_sat_f64_u(e4) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if G != -3 {
		goto af
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = Y | h<<16
	ck = b + as
	cl = Y << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(Y+ck+cl&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eK
	e5 = *(*float64)(unsafe.Add(a, uint32(ck+cl+Y&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e5
	goto a
ae:
	t = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dq = base.B2i32(t == x)
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	E = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if E < 65536 {
		goto h
	}
	if W != -1 {
		goto h
	}
	bZ = 0
	if dq|base.B2i32(x == bZ) == bZ {
		goto h
	}
	au = E & 65535
	b0 = b + t
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+6)))
	if int32(uint32(E)>>16) != dr {
		b3 = au
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = b + ds
	b2 = au << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(b1+au+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	e2 = *(*float64)(unsafe.Add(a, uint32(b1+b2+E&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e2
	goto a
x:
	X = b + t
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(X)+6)))
	if b7 != 0 {
		goto ag
	}
	ay = *(*int32)(unsafe.Add(a, uint32(X)+12))
	az = l * 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+ay+az+16))))
	if dC&1 == 0 {
		goto ah
	}
	b8 = ay
	b9 = az + 8
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(b+b9+b8)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(ca)
	if ca != 0 {
		goto aj
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto a
y:
	dB = *(*int32)(unsafe.Add(a, uint32(b5+b6*F)))
	if dB != d {
		goto d
	}
	l = F
	goto x
ak:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(dy) <= uint32(F) {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, _consts[30]))
	dA = *(*int32)(unsafe.Add(a, uint32(b+dz+aw&65535*24)+8))
	b5 = b + dA + 8
	b6 = 12
	goto y
al:
	dw = *(*int32)(unsafe.Add(a, _consts[62]))
	if W != dw {
		goto d
	}
	if x == 0 {
		goto am
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+x)+4)))
	if dx&16 == 0 {
		goto d
	}
am:
	if t != 0 {
		l = av
		goto x
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	goto a
z:
	ax = b + b4
	if aw&65535 != 0 {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if du <= F {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b5 = b + dv
	b6 = 20
	goto y
w:
	if t == x {
		goto an
	}
	if x != 0 {
		goto d
	}
an:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b+t)+6)))
	aw = dt
	F = b3
	b4 = t
	goto z
h:
	av = E & 65535
	if -1 < W {
		goto al
	}
	if W == -2 {
		aw = h
		F = av
		b4 = k
		goto z
	}
	b3 = av
	goto w
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cc = b + dL
	cd = l << 3
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(cc+l+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	e3 = *(*float64)(unsafe.Add(a, uint32(cc+cd+l&65528+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e3
	goto a
ah:
	dJ = m.G0
	f = dJ - 48
	m.G0 = f
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = dK + (ay + az)
	c6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+17)))
	if N != 58 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = N
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c1
	*(*int64)(unsafe.Add(a, uint32(f))) = c1
	Fn2622(m, f+32, f)
	a = m.M
	eH = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eI
aq:
	m.G0 = f + 48
	goto a
ag:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[30]))
	dF = *(*int32)(unsafe.Add(a, uint32(b+dE+b7*24)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+dF+l*12+16))))
	if dG&1 == dD {
		goto ao
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b8 = dH
	b9 = l<<3 + l&65528 + 8
	goto ai
aj:
	eD = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eG
	Fn1724(m, l0, c+80, c+64)
	a = m.M
	dI = m.ExcPending
	if dI == 0 {
		goto a
	}
r:
	return
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(l0))) = c6
	goto aq
f:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[30]))
	ef = *(*int32)(unsafe.Add(a, uint32(b+ee+h*24)+8))
	n = b + ef + 8
	o = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == ed {
		goto i
	}
	aK = aJ & 65535
	if uint32(o) <= uint32(aK) {
		goto i
	}
	aL = n + aK*12
	eg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eg != d {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eh&1 == 0 {
		p = aJ
		i = aK
		q = aL
		goto c
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM == 0 {
		goto j
	}
	aN = aM & 65535
	if uint32(o) <= uint32(aN) {
		goto j
	}
	aO = n + aN*12
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ei != d {
		goto j
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if ej&1 == 0 {
		p = aM
		i = aN
		q = aO
		goto c
	}
j:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP == 0 {
		goto k
	}
	aQ = aP & 65535
	if uint32(o) <= uint32(aQ) {
		goto k
	}
	aR = n + aQ*12
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ek != d {
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if el&1 == 0 {
		p = aP
		i = aQ
		q = aR
		goto c
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS == 0 {
		goto l
	}
	aT = aS & 65535
	if uint32(o) <= uint32(aT) {
		goto l
	}
	aU = n + aT*12
	em = *(*int32)(unsafe.Add(a, uint32(aU)))
	if em != d {
		goto l
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if en&1 == 0 {
		p = aS
		i = aT
		q = aU
		goto c
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aV == 0 {
		goto m
	}
	aW = aV & 65535
	if uint32(o) <= uint32(aW) {
		goto m
	}
	aX = n + aW*12
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo != d {
		goto m
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if ep&1 == 0 {
		p = aV
		i = aW
		q = aX
		goto c
	}
m:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aY == 0 {
		goto n
	}
	aZ = aY & 65535
	if uint32(o) <= uint32(aZ) {
		goto n
	}
	a0 = n + aZ*12
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eq != d {
		goto n
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if er&1 == 0 {
		p = aY
		i = aZ
		q = a0
		goto c
	}
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == 0 {
		goto o
	}
	a2 = a1 & 65535
	if uint32(o) <= uint32(a2) {
		goto o
	}
	a3 = n + a2*12
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if es != d {
		goto o
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if et&1 == 0 {
		p = a1
		i = a2
		q = a3
		goto c
	}
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto b
	}
	a5 = a4 & 65535
	if uint32(o) <= uint32(a5) {
		goto b
	}
	a6 = n + a5*12
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eu != d {
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if ev&1 == 0 {
		p = a4
		i = a5
		q = a6
		goto c
	}
	goto b
af:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aA != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[62]))
	if G != dP {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+cm)+4)))
	cn = 0
	if (int32(uint32(dQ)>>4)|base.B2i32(cm == cn))&1 == cn {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if co != 0 {
		goto ar
	}
	cp = s
as:
	if co != j {
		goto at
	}
	cq = s
au:
	aB = b + cq
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = G
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto a
p:
	H = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(u+k)+8))
	aC = u + cj
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if -1 < aD {
		goto av
	}
	if aD == -2 {
		aE = k
		goto A
	}
	if aa != Z {
		goto aw
	}
	aE = aa
A:
	ab = u + aE
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+6)))
	if cr != 0 {
		goto ax
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dR <= I {
		z = H
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cs = u + dS
	ct = 20
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(cs+ct*I)))
	if dW == d {
		goto az
	}
	cu = 0
aA:
	J = cu
aB:
	if J == 0 {
		goto f
	}
	if G != -2 {
		goto aC
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[30]))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if aF != 0 {
		goto aD
	}
	cw = r + 12
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = J + -1
	if aF != 0 {
		goto aF
	}
	cy = 20
aG:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d0+cx*cy+16))))
	if d1&1 != 0 {
		aG = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+h<<2&28))) = cx | h<<16
	aG = k
B:
	if J != -1 {
		goto aH
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto a
ar:
	cp = l3 + 48
	goto as
at:
	cq = cp
	goto au
e:
	J = z
	goto aB
av:
	dX = *(*int32)(unsafe.Add(a, _consts[62]))
	if aD != dX {
		z = H
		goto e
	}
	if Z == 0 {
		goto aI
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(u+Z)+4)))
	if dY&16 == 0 {
		z = H
		goto e
	}
aI:
	if aa != 0 {
		goto aJ
	}
	cv = -1
aK:
	z = cv
	goto e
aw:
	if Z != 0 {
		z = H
		goto e
	}
	aE = aa
	goto A
ax:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(dT) <= uint32(I) {
		z = H
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, _consts[30]))
	dV = *(*int32)(unsafe.Add(a, uint32(u+dU+cr*24)+8))
	cs = u + dV + 8
	ct = 12
	goto ay
az:
	cu = I + 1
	goto aA
aJ:
	cv = I + 1
	goto aK
aC:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(b+s)))
	if cz != 0 {
		goto aL
	}
	cA = s
aM:
	if cz != j {
		goto aN
	}
	cB = s
aO:
	ac = b + cB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	aG = aA
	goto B
aD:
	cw = b + dZ + aF*24 + 8
	goto aE
aF:
	cy = 12
	goto aG
aL:
	cA = l3 + 48
	goto aM
aN:
	cB = cA
	goto aO
aH:
	v = J + -1
	ad = b + aG
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if cC != 0 {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aI = v * 20
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH+aI+16))))
	if d3&1 == 0 {
		goto aQ
	}
	cD = aI + 8
	cE = aH
aR:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 6
	cF = *(*int32)(unsafe.Add(a, uint32(b+cD+cE)))
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_convert_i32_u(cF)
	if cF != 0 {
		goto aS
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto a
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cH = b + ec
	cI = v << 3
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(cH+v+cI&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eR
	e6 = *(*float64)(unsafe.Add(a, uint32(cH+cI+v&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e6
	goto a
aQ:
	ea = m.G0
	g = ea - 48
	m.G0 = g
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = eb + (aH + aI)
	c7 = *(*float64)(unsafe.Add(a, uint32(cG)+8))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+17)))
	if O != 58 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(g))) = c4
	Fn2622(m, g+32, g)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eQ
aV:
	m.G0 = g + 48
	goto a
aP:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[30]))
	d6 = *(*int32)(unsafe.Add(a, uint32(b+d5+cC*24)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d6+v*12+16))))
	if d7&1 == d4 {
		goto aT
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cD = v<<3 + v&-8 + 8
	cE = d8
	goto aR
aS:
	eL = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eO
	Fn1724(m, l0, c+48, c+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto r
	}
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l0))) = c7
	goto aV
U:
	cN = 0
	cO = 81920
	cP = Fn2534(m, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = cP
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cP+cQ, cN, cO)
	ey = *(*int32)(unsafe.Add(a, _consts[57]))
	cR = ey
	cS = cQ
	goto V
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var co, fu, b, fv, fw, fx, cp, cq, g, o, k, K, L, fy, aq, aN int32
	var cr, fz, fA, fB, aO, fC, fD, cs, ct, aP, fE, fF, aQ, cu, W, aR int32
	var aS, cv, cw, aT, cx, cy, cz, fG, aU, fH, fI, fJ, fK, aV, fL, fM int32
	var cA, cB, aW, fN, fO, aX, cC, X, aY, aZ, cD, cE, ar, a0, fP, fQ int32
	var cF, cG, a1, fR, fS, a2, cH, Y, a3, a4, cI, cJ, as, at, fT, fU int32
	var fV, fW, cK, fX, a5, fY, fZ, Z, B, d, a6, cL, cM, cN, cO, cP int32
	var cQ, cR, a7, a8, au, aa, a9, ba, f0, cS, n, C, e, f, ab, bb int32
	var f1, cT, cU, bc, f2, cV, cW, c, N, ac, f3, O, s, cX, cY, f4 int32
	var f5, f6, bd, f7, f8, cZ, c0, be, f9, ga, bf, c1, ad, bg, bh, c2 int32
	var c3, bi, c4, c5, c6, gb, av, gc, bj, bk, bl, c7, gd, c8, c9, bm int32
	var ge, gf, bn, da, ae, bo, bp, db, dc, gg, gh, bq, br, aw, gi, dd int32
	var de, df, dg, dh, di, ax, gj, gk, gl, gm, gn, x, bs, dj, dk, dl int32
	var dm, dn, ay, do, t, gp, y, dp, dq, dr, ds, bt, q, bu, dt, az int32
	var du, aA, dv, dw, bv, dx, dy, dz, aB, aC, af, gq, P, dA, bw, gr int32
	var bx, dB, dC, z, by, Q, bz, gs, gt, dD, dE, bA, gu, gv, bB, dF int32
	var ag, bC, bD, dG, dH, bE, gw, R, bF, dI, ah, aD, bG, bH, dJ, dK int32
	var dL, gx, dM, gy, dN, dO, aE, dP, dQ, bI, aF, dR, dS, gz, dT, dU int32
	var D, gA, ai, dV, dW, dX, dY, dZ, gB, d0, bJ, gC, bK, d1, S, bL int32
	var aG, bM, gD, gE, d2, d3, bN, gF, gG, bO, d4, aj, bP, bQ, d5, d6 int32
	var bR, gH, bS, d7, d8, d9, aH, bT, gI, gJ, ea, eb, bU, gK, gL, bV int32
	var ec, ak, bW, bX, ed, ee, bY, gM, bZ, gN, gO, ef, eg, b0, gP, gQ int32
	var b1, eh, al, b2, b3, ei, ej, ek, gR, aI, am, aJ, u, r, el, em int32
	var en, gS, gT, h, i, j, gU, gV, b4, b5, b6, b7, eo, ep, E, F int32
	var G, eq, T, an, H, I, er, aK, b8, es, et, gW, eu, ev, ew, gX int32
	var ex, aL, b9, ey, ez, gY, eA, eB, eC, gZ, eD, U, V int32
	var l, g0, ca, eE, eF, eG, eH, g1, g2, g3, cb, eI, eJ, eK, eL, g4 int64
	var cc, eM, eN, eO, eP, g5, g6, g7, cd, eQ, eR, eS, eT, g8, g9, ce int64
	var ao, ha, cf, eU, eV, eW, eX, hb, ap, hc, hd, J, p, v, cg, eY int64
	var eZ, e0, e1, he, hf, hg, e2, e3, ch, e4, A, ci, e5, e6, e7, e8 int64
	var e9, hh, aM, hi, hj, fa, w, hk, cj, fb, fc, fd, fe, hl, ck, ff int64
	var fg, fh, fi, hm, cl, fj, fk, fl, fm, hn, cm, fn, fo, fp, fq, ho int64
	var hp, fr, hq, cn, fs, ft int64
	_, _, _, _ = fw, f1, f2, f3
	co = 0
	fu = m.G0
	b = fu - 320
	m.G0 = b
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fv != 0 {
		goto T
	}
	fw = Fn1686(m, l0)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fx == 0 {
		eD = b
		goto U
	}
T:
	cp = b + 32
	cq = cp | 10
	g = l1
	o = l2
	k = 0
	l = 0
	K = co
	L = co
d:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fy {
	case 0:
		U = b
		V = k
		goto g
	default:
	case 9, 10, 11, 12, 13, 32:
		goto V
	case 37:
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fH - fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fJ
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fK != 37 {
		goto Y
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aV == fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	ar = fM
aa:
	if uint32(ar+-9) < 5 {
		goto q
	}
	if ar == 32 {
		goto q
	}
	as = g + 1
	at = ar
r:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at == fT {
		goto ab
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g5 < 0 {
		goto ac
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU + -1
ac:
	if -1 < at {
		U = b
		V = k
		goto g
	}
	if k != 0 {
		U = b
		V = k
		goto g
	}
	eD = b
U:
	U = eD
	V = -1
g:
	m.G0 = U + 320
	return V
h:
	if an == 0 {
		U = b
		V = T
		goto g
	}
	if H == 0 {
		goto s
	}
	fs = *(*int64)(unsafe.Add(a, uint32(H+-8)))
	er = int32(1) << (uint(base.I32_wrap_i64(fs)) % 32)
	aK = H - er
	b8 = int32(int64(base.I32_wrap_i64(int64(uint64(fs)>>5))) + int64(er))
	if 32768 < uint32(b8+4) {
		goto ad
	}
	es = 32 - base.I32_clz(b8+3)
	et = es & 65535 << 2
	gW = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(es)&65535)%64))+-4))) = gW
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[63]))) = aK
ae:
	if I == 0 {
		goto t
	}
	ft = *(*int64)(unsafe.Add(a, uint32(I+-8)))
	ex = int32(1) << (uint(base.I32_wrap_i64(ft)) % 32)
	aL = I - ex
	b9 = int32(int64(base.I32_wrap_i64(int64(uint64(ft)>>5))) + int64(ex))
	if 32768 < uint32(b9+4) {
		goto af
	}
	ey = 32 - base.I32_clz(b9+3)
	ez = ey & 65535 << 2
	gY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ey)&65535)%64))+-4))) = gY
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[63]))) = aL
ag:
	U = b
	V = T
	goto g
e:
	if k != 0 {
		goto ah
	}
	eq = -1
ai:
	T = eq
	an = E
	H = F
	I = G
	goto h
u:
	ep = 0
	E = 1
	F = ep
	G = ep
	goto e
v:
	E = n
	F = eo
	G = z
	goto e
aj:
	eo = 0
	goto v
n:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a6+-48)&255) <= 9 {
		goto ak
	}
	au = Z
	aa = 0
	a9 = a6
al:
	if a9&255 == 109 {
		goto am
	}
	cS = a9
	n = 0
	C = au
	e = K
	f = L
an:
	ab = C + 1
	switch cS&255 + -65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto ao
	default:
		E = n
		F = e
		G = f
		goto e
	case 11:
		goto ap
	case 39:
		goto aq
	case 41:
		c = ab
		N = 3
		goto f
	case 43:
		goto ar
	case 51, 57:
		goto as
	}
at:
	cK = aU + -48
	if 9 < uint32(cK) {
		goto w
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fX != 36 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = o
	if 49 < uint32(aU) {
		goto au
	}
	a5 = o
av:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5 + 4
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = g + 3
	B = o
	d = fY
	goto n
aw:
	Z = g + 2
	B = o
	d = 0
	goto n
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch aU + -37 {
	case 0:
		goto X
	default:
		goto at
	case 5:
		goto aw
	}
V:
	aq = g
x:
	aN = aq + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(cr+-9) < 5 {
		aq = aN
		goto x
	}
	if cr == 32 {
		aq = aN
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(fz - fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fB
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aO == fC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO + 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = fD
ay:
	if uint32(aT+-9) < 5 {
		goto y
	}
	if aT == 32 {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g1 < 0 {
		cz = cx
		goto az
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	cz = cy
az:
	g2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = aq + 1
	l = g2 + l + base.I64_extend_i32_s(cz-fG)
	goto d
ax:
	g0 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ca = g0 + base.I64_extend_i32_s(cs-ct)
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eE == 0 {
		goto aA
	}
	if eE <= ca {
		aQ = cs
		cu = ct
		goto aB
	}
aA:
	aP = Fn1687(m, l0)
	a = m.M
	if -1 < aP {
		goto aC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = fE
	cu = fF
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ca + base.I64_extend_i32_s(cu-aQ)
	cw = -1
aD:
	aT = cw
	goto ay
aC:
	eF = ca + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eG == 0 {
		aS = aR
		goto z
	}
	eH = eG - eF
	if base.I64_extend_i32_s(aR-W) <= eH {
		aS = aR
		goto z
	}
	aS = W + base.I32_wrap_i64(eH)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eF + base.I64_extend_i32_s(cv-W)
	if uint32(cv) < uint32(W) {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(W+-1))) = uint8(aP)
aE:
	cw = aP
	goto aD
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a0 == fP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 + 1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	as = g
	at = fQ
	goto r
Z:
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cb = g3 + base.I64_extend_i32_s(cA-cB)
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eI == 0 {
		goto aG
	}
	if eI <= cb {
		aX = cA
		cC = cB
		goto aH
	}
aG:
	aW = Fn1687(m, l0)
	a = m.M
	if -1 < aW {
		goto aI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = fN
	cC = fO
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cb + base.I64_extend_i32_s(cC-aX)
	cE = -1
aJ:
	ar = cE
	goto aa
aI:
	eJ = cb + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eK == 0 {
		aZ = aY
		goto A
	}
	eL = eK - eJ
	if base.I64_extend_i32_s(aY-X) <= eL {
		aZ = aY
		goto A
	}
	aZ = X + base.I32_wrap_i64(eL)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eJ + base.I64_extend_i32_s(cD-X)
	if uint32(cD) < uint32(X) {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(X+-1))) = uint8(aW)
aK:
	cE = aW
	goto aJ
aF:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cc = g4 + base.I64_extend_i32_s(cF-cG)
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eM == 0 {
		goto aL
	}
	if eM <= cc {
		a2 = cF
		cH = cG
		goto aM
	}
aL:
	a1 = Fn1687(m, l0)
	a = m.M
	if -1 < a1 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = fR
	cH = fS
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cc + base.I64_extend_i32_s(cH-a2)
	cJ = -1
aO:
	as = g
	at = cJ
	goto r
aN:
	eN = cc + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eO == 0 {
		a4 = a3
		goto B
	}
	eP = eO - eN
	if base.I64_extend_i32_s(a3-Y) <= eP {
		a4 = a3
		goto B
	}
	a4 = Y + base.I32_wrap_i64(eP)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a4
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eN + base.I64_extend_i32_s(cI-Y)
	if uint32(cI) < uint32(Y) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(Y+-1))) = uint8(a1)
aP:
	cJ = a1
	goto aO
ab:
	g6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = as + 1
	l = g6 + l + base.I64_extend_i32_s(fV-fW)
	goto d
w:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = g + 1
	B = o + 4
	d = fZ
	goto n
au:
	a5 = o + cK<<2 + -4
	goto av
ak:
	cL = Z
	cM = 0
	cN = a6
aQ:
	cO = 10
	cP = 255
	cQ = -48
	cR = cM*cO + cN&cP + cQ
	a7 = cL + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((a8+cQ)&cP) < uint32(cO) {
		cL = a7
		cM = cR
		cN = a8
		goto aQ
	}
	au = a7
	aa = cR
	a9 = a8
	goto al
am:
	ba = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	cS = f0
	n = base.B2i32(d != ba)
	C = au + 1
	e = ba
	f = ba
	goto an
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f3 = base.B2i32(ac&47 == 3)
	if ac&47 == 3 {
		goto aR
	}
	O = N
aS:
	if ac&47 == 3 {
		goto aT
	}
	s = ac
aU:
	switch s + -91 {
	case 0:
		ce = l
		av = aa
		goto C
	default:
	case 8:
		goto aV
	case 19:
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(f4 - f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f6
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bd == f7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd + 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bi = f8
aY:
	if uint32(bi+-9) < 5 {
		goto D
	}
	if bi == 32 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if g8 < 0 {
		c6 = c4
		goto aZ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5
	c6 = c5
aZ:
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ce = g9 + l + base.I64_extend_i32_s(c6-gb)
	av = aa
C:
	ao = base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ao
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(gc - bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == 0 {
		bl = bk
		goto E
	}
	if base.I64_extend_i32_s(bk-bj) <= ao {
		bl = bk
		goto E
	}
	bl = bj + base.I32_wrap_i64(ao)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bl
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c7 == gd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7 + 1
a1:
	hb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if hb < 0 {
		goto a2
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg + -1
a2:
	switch s + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto a3
	default:
		h = e
		i = f
		j = c
	case 23, 47, 55:
		ax = 16
		goto j
	case 26, 34, 50:
		goto a4
	case 35, 52:
		goto a5
	case 40:
		goto a6
	case 46:
		goto a7
	}
a:
	hq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b4 = k + base.B2i32(d != 0)
	cn = hq + ce + base.I64_extend_i32_s(gU-gV)
	b5 = h
	b6 = i
	b7 = j
F:
	g = b7 + 1
	o = B
	k = b4
	l = cn
	K = b5
	L = b6
	goto d
ao:
	c = C
	N = 0
	goto f
ap:
	c = ab
	N = 2
	goto f
as:
	c = ab
	N = 1
	goto f
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f2 = base.B2i32(bc == 108)
	if bc == 108 {
		goto a8
	}
	cV = ab
a9:
	if bc == 108 {
		goto ba
	}
	cW = 1
bb:
	c = cV
	N = cW
	goto f
aq:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	f1 = base.B2i32(bb == 104)
	if bb == 104 {
		goto bc
	}
	cT = ab
bd:
	if bb == 104 {
		goto be
	}
	cU = -1
bf:
	c = cT
	N = cU
	goto f
bc:
	cT = C + 2
	goto bd
be:
	cU = -2
	goto bf
a8:
	cV = C + 2
	goto a9
ba:
	cW = 3
	goto bb
aR:
	O = 1
	goto aS
aW:
	if d == 0 {
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	}
	switch O + 2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2, 3:
		goto bi
	default:
		b4 = k
		cn = l
		b5 = e
		b6 = f
		b7 = c
		goto F
	case 5:
		goto bj
	}
aV:
	cX = 1
	if cX < aa {
		goto bk
	}
	cY = cX
bl:
	ce = l
	av = cY
	goto C
aT:
	s = ac | 32
	goto aU
bk:
	cY = aa
	goto bl
bj:
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bi:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bh:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
bg:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	g = c + 1
	o = B
	K = e
	L = f
	goto d
aX:
	g7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cd = g7 + base.I64_extend_i32_s(cZ-c0)
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eQ == 0 {
		goto bm
	}
	if eQ <= cd {
		bf = cZ
		c1 = c0
		goto bn
	}
bm:
	be = Fn1687(m, l0)
	a = m.M
	if -1 < be {
		goto bo
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = f9
	c1 = ga
bn:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cd + base.I64_extend_i32_s(c1-bf)
	c3 = -1
bp:
	bi = c3
	goto aY
bo:
	eR = cd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eS == 0 {
		bh = bg
		goto G
	}
	eT = eS - eR
	if base.I64_extend_i32_s(bg-ad) <= eT {
		bh = bg
		goto G
	}
	bh = ad + base.I32_wrap_i64(eT)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bh
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eR + base.I64_extend_i32_s(c2-ad)
	if uint32(c2) < uint32(ad) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(ad+-1))) = uint8(be)
bq:
	c3 = be
	goto bp
a0:
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cf = ha + base.I64_extend_i32_s(c8-c9)
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eU == 0 {
		goto br
	}
	if eU <= cf {
		bn = c8
		da = c9
		goto bs
	}
br:
	bm = Fn1687(m, l0)
	a = m.M
	if -1 < bm {
		goto bt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = ge
	da = gf
bs:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cf + base.I64_extend_i32_s(da-bn)
	dc = -1
bu:
	if dc < 0 {
		E = n
		F = e
		G = f
		goto e
	}
	goto a1
bt:
	eV = cf + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if eW == 0 {
		bp = bo
		goto H
	}
	eX = eW - eV
	if base.I64_extend_i32_s(bo-ae) <= eX {
		bp = bo
		goto H
	}
	bp = ae + base.I32_wrap_i64(eX)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bp
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = eV + base.I64_extend_i32_s(db-ae)
	if uint32(db) < uint32(ae) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(ae+-1))) = uint8(bm)
bv:
	dc = bm
	goto bu
o:
	gq = base.B2i32(s != 99)
	if s != 99 {
		goto bw
	}
	P = av + 1
bx:
	if O != 1 {
		goto by
	}
	if n == 0 {
		dB = d
		goto bz
	}
	dA = P << 2
	bw = Fn929(m, dA+16, 4)
	a = m.M
	if bw == 0 {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = base.I64_extend_i32_u(dA)<<5 | 4
	bx = bw + 16
bB:
	if bx == 0 {
		goto u
	}
	dB = bx
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	dC = 0
	z = dB
	by = P
bC:
	Q = dC
p:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bz == gs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bE = gt
bE:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bE+1))))
	if gw == 0 {
		goto bF
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bE)
	R = b + 28
	bF = b + 27
	dI = b + 304
	if dI != 0 {
		goto bG
	}
	ah = 33776148
bH:
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bF != 0 {
		goto bI
	}
	if aD != 0 {
		goto k
	}
	D = 0
i:
	if D == -2 {
		goto p
	}
	if D == -1 {
		goto aj
	}
	if z == 0 {
		ai = Q
		goto bJ
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(z+Q<<2))) = gA
	ai = Q + 1
bJ:
	if n == 0 {
		Q = ai
		goto p
	}
	if ai != by {
		Q = ai
		goto p
	}
	dV = 1
	dW = by<<(uint(dV)%32) | dV
	dX = Fn931(m, z, dW<<2)
	a = m.M
	if dX != 0 {
		dC = ai
		z = dX
		by = dW
		goto bC
	}
	E = 1
	F = 0
	G = z
	goto e
I:
	q = dd
	bu = ds
J:
	switch bu {
	case 0:
		goto bK
	default:
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az == 45 {
		goto bL
	}
	if az == 0 {
		E = n
		F = e
		G = f
		goto e
	}
	if az != 93 {
		aB = q
		aC = az
		goto l
	}
	af = q
	goto o
bM:
	ds = 1
	bt = aw ^ 1
	goto I
a3:
	Fn1692(m, b, l0, O, 0)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hd == 0-base.I64_extend_i32_s(gl-gm) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	switch O {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		h = e
		i = f
		j = c
		goto a
	}
j:
	ap = Fn1691(m, l0, ax, 0, -1)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hc == 0-base.I64_extend_i32_s(gj-gk) {
		T = k
		an = n
		H = e
		I = f
		goto h
	}
	if s != 112 {
		goto K
	}
	if d == 0 {
		goto K
	}
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
a6:
	ax = 0
	goto j
a5:
	ax = 10
	goto j
a7:
	ax = 8
	goto j
a4:
	switch s + -99 {
	case 0, 16:
		goto bQ
	default:
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = base.B2i32(br == 94)
	base.MemoryFill(m, b+32, aw, int32(257))
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gi)
	if br == 94 {
		goto bR
	}
	dd = c + 1
bS:
	if br == 94 {
		goto bT
	}
	de = 1
bU:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+de))))
	if df == 45 {
		goto bV
	}
	if df == 93 {
		goto bW
	}
	goto bM
bQ:
	base.MemoryFill(m, b+32, int32(255), int32(257))
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(gh)
	if s != 115 {
		af = c
		goto o
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = bq
	*(*uint8)(unsafe.Add(a, uint32(cq)+4)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(bq)
	af = c
	goto o
bR:
	dd = c + 2
	goto bS
L:
	ds = 0
	bt = di
	goto I
bW:
	dh = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(dh)
	di = dh
	goto L
bV:
	dg = aw ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(dg)
	di = dg
	goto L
bT:
	de = 2
	goto bU
K:
	if d == 0 {
		h = e
		i = f
		j = c
		goto a
	}
	switch O + 2 {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2, 3:
		goto bZ
	default:
		h = e
		i = f
		j = c
		goto a
	case 5:
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	h = e
	i = f
	j = c
	goto a
bZ:
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(ap)
	h = e
	i = f
	j = c
	goto a
bY:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ap)
	h = e
	i = f
	j = c
	goto a
bX:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	h = e
	i = f
	j = c
	goto a
bP:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	h = e
	i = f
	j = c
	goto a
bO:
	gp = m.G0
	y = gp - 32
	m.G0 = y
	A = J & 9223372036854775807
	if uint64(A+-4899634919602388992) <= uint64(A+-4323737117252386816) {
		goto b0
	}
	ci = int64(uint64(p)>>60) | A<<4
	e5 = p & 1152921504606846975
	if uint64(e5) <= 576460752303423488 {
		goto b1
	}
	w = ci + 4611686018427387905
b:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_reinterpret_i64(w | J&int64(-9223372036854775807-1))
	h = e
	i = f
	j = c
	goto a
bN:
	gn = m.G0
	x = gn - 32
	m.G0 = x
	v = J & 9223372036854775807
	if uint64(v+-4647433340469641216) <= uint64(v+-4575938696385134592) {
		goto b2
	}
	bs = base.I32_wrap_i64(int64(uint64(v) >> 25))
	cg = v & 33554431
	eY = 16777216
	if cg == eY {
		goto b3
	}
	dj = base.B2i32(uint64(eY) < uint64(cg))
b4:
	if dj == 0 {
		goto b5
	}
	t = bs + 1073741825
c:
	m.G0 = x + 32
	*(*float32)(unsafe.Add(a, uint32(d))) = base.F32_reinterpret_i32(t | base.I32_wrap_i64(int64(uint64(J)>>32))&-2147483648)
	h = e
	i = f
	j = c
	goto a
b2:
	eZ = 9223090561878065152
	if v == eZ {
		goto b6
	}
	dl = base.B2i32(uint64(eZ) < uint64(v))
b7:
	if dl != 0 {
		goto b8
	}
	if uint64(v) <= 4647433340469641215 {
		goto b9
	}
	t = 2139095040
	goto c
b5:
	dk = bs + 1073741824
	if p|(cg^16777216) != 0 {
		t = dk
		goto c
	}
	t = dk + bs&1
	goto c
b3:
	dj = base.B2i32(p != 0)
	goto b4
b8:
	t = base.I32_wrap_i64(int64(uint64(v)>>25))&4194303 | 2143289344
	goto c
b6:
	dl = base.B2i32(p != 0)
	goto b7
b9:
	dm = base.I32_wrap_i64(int64(uint64(v) >> 48))
	dn = 16257 - dm
	if !(uint32(dn) <= 112) {
		t = 0
		goto c
	}
	e0 = J&281474976710655 | 281474976710656
	Fn2701(m, x+16, p, e0, (dm+-1)&127)
	a = m.M
	Fn2700(m, x, p, e0, dn)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ay = base.I32_wrap_i64(int64(uint64(e1) >> 25))
	he = *(*int64)(unsafe.Add(a, uint32(x)))
	hf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(x)+24))
	e2 = 0
	e3 = he | base.I64_extend_i32_u(base.B2i32(hf|hg != e2))
	ch = e1 & 33554431
	e4 = 16777216
	if ch == e4 {
		goto ca
	}
	do = base.B2i32(uint64(ch) < uint64(e4))
cb:
	if do == 0 {
		t = ay + 1
		goto c
	}
	if e3|(ch^16777216) != 0 {
		t = ay
		goto c
	}
	t = ay&1 + ay
	goto c
ca:
	do = base.B2i32(e3 == e2)
	goto cb
b0:
	e7 = 9223090561878065152
	if A == e7 {
		goto cc
	}
	dp = base.B2i32(uint64(e7) < uint64(A))
cd:
	if dp != 0 {
		goto ce
	}
	if uint64(A) <= 4899634919602388991 {
		goto cf
	}
	w = 9218868437227405312
	goto b
b1:
	e6 = ci + 4611686018427387904
	if e5 != 576460752303423488 {
		w = e6
		goto b
	}
	w = e6 + ci&1
	goto b
ce:
	w = (int64(uint64(p)>>60)|A<<4)&2251799813685247 | 9221120237041090560
	goto b
cc:
	dp = base.B2i32(p != 0)
	goto cd
cf:
	dq = base.I32_wrap_i64(int64(uint64(A) >> 48))
	dr = 15361 - dq
	if !(uint32(dr) <= 112) {
		w = 0
		goto b
	}
	e8 = J&281474976710655 | 281474976710656
	Fn2701(m, y+16, p, e8, (dq+-1)&127)
	a = m.M
	Fn2700(m, y, p, e8, dr)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(y)))
	hh = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aM = int64(uint64(e9)>>60) | hh<<4
	hi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	hj = *(*int64)(unsafe.Add(a, uint32(y)+24))
	fa = e9&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(hi|hj != 0))
	if !(uint64(fa) < 576460752303423489) {
		w = aM + 1
		goto b
	}
	if fa != 576460752303423488 {
		w = aM
		goto b
	}
	w = aM&1 + aM
	goto b
bK:
	dt = 1
	q = q + dt
	bu = dt
	goto J
l:
	*(*uint8)(unsafe.Add(a, uint32(b+32+aC)+1)) = uint8(bt)
	q = aB
	bu = 0
	goto J
bL:
	du = 45
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aA == 0 {
		aB = q
		aC = du
		goto l
	}
	if aA == 93 {
		aB = q
		aC = du
		goto l
	}
	dv = q + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if uint32(dw) < uint32(aA) {
		goto cg
	}
	dz = aA
ch:
	aB = dv
	aC = dz
	goto l
cg:
	bv = dw
ci:
	*(*uint8)(unsafe.Add(a, uint32(cp|1+bv))) = uint8(bt)
	dx = bv + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(dx) < uint32(dy) {
		bv = dx
		goto ci
	}
	dz = dy
	goto ch
bw:
	P = 31
	goto bx
m:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ho < 0 {
		en = el
		goto cj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	en = em
cj:
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fr = hp + base.I64_extend_i32_s(en-gS)
	if fr == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if gq|base.B2i32(fr == ao) == 0 {
		T = k
		an = n
		H = u
		I = r
		goto h
	}
	if n == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
ck:
	if s == 99 {
		h = u
		i = r
		j = af
		goto a
	}
	if r == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r+am<<2))) = 0
cl:
	if u != 0 {
		goto cm
	}
	h = 0
	i = r
	j = af
	goto a
by:
	if n == 0 {
		goto cn
	}
	bJ = Fn929(m, P+16, 4)
	a = m.M
	if bJ == 0 {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = base.I64_extend_i32_u(P)<<5 | 4
	bK = bJ + 16
cp:
	if bK == 0 {
		goto u
	}
	d1 = 0
	S = bK
	bL = P
cq:
	aG = d1
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bM == gD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bR = gE
ct:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bR+1))))
	if gH != 0 {
		goto cu
	}
	am = aG
	aJ = S
	u = S
	r = 0
	goto m
bA:
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = 48
	bx = gr
	goto bB
bF:
	dY = 0
	dZ = b + 304
	if dZ != 0 {
		goto cv
	}
	d0 = 1
cw:
	if d0 != 0 {
		am = Q
		aJ = z
		u = dY
		r = z
		goto m
	}
	eo = dY
	goto v
bD:
	hk = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cj = hk + base.I64_extend_i32_s(dD-dE)
	fb = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fb == 0 {
		goto cx
	}
	if fb <= cj {
		bB = dD
		dF = dE
		goto cy
	}
cx:
	bA = Fn1687(m, l0)
	a = m.M
	if -1 < bA {
		goto cz
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = gu
	dF = gv
cy:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cj + base.I64_extend_i32_s(dF-bB)
	dH = -1
cA:
	bE = dH
	goto bE
cz:
	fc = cj + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fd == 0 {
		bD = bC
		goto M
	}
	fe = fd - fc
	if base.I64_extend_i32_s(bC-ag) <= fe {
		bD = bC
		goto M
	}
	bD = ag + base.I32_wrap_i64(fe)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bD
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fc + base.I64_extend_i32_s(dG-ag)
	if uint32(dG) < uint32(ag) {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(ag+-1))) = uint8(bA)
cB:
	dH = bA
	goto cA
bG:
	ah = dI
	goto bH
N:
	*(*int32)(unsafe.Add(a, uint32(ah))) = dU
	D = -2
	goto i
O:
	D = dT
	goto i
k:
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = 25
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	dT = -1
	goto O
bI:
	if aD == 0 {
		goto cC
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dO = int32(uint32(dN) >> 3)
	if 7 < uint32(dO+-16|(aD>>26+dO)) {
		goto k
	}
	aE = 0
	dP = aD
	dQ = dN
	bI = b + 28
cD:
	aF = dQ&255 + -128 | dP<<6
	if aF < 0 {
		goto cE
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR
	if R == dR {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
cF:
	D = 1 - aE
	goto i
cC:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bH = base.I32_extend8_s(bG)
	if bH < 0 {
		goto cG
	}
	if R == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
cH:
	D = base.B2i32(bH != 0)
	goto i
cG:
	dJ = *(*int32)(unsafe.Add(a, _consts[65]))
	if dJ != 0 {
		dL = dJ
		goto cI
	}
	dK = 33776120
	*(*int32)(unsafe.Add(a, _consts[65])) = dK
	dL = dK
cI:
	gx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gx != 0 {
		goto cJ
	}
	if R == 0 {
		dT = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH & 57343
	D = 1
	goto i
cJ:
	dM = bG + -194
	if 50 < uint32(dM) {
		goto k
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[66])))
	dU = gy
	goto N
cE:
	if aE == 0 {
		dU = aF
		goto N
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if dS < -64 {
		aE = aE + -1
		dP = aF
		dQ = dS
		bI = bI + 1
		goto cD
	}
	goto k
cv:
	gB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = base.B2i32(gB == 0)
	goto cw
cn:
	if d == 0 {
		goto P
	}
	aH = 0
cK:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bT == gI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT + 1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bY = gJ
cM:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+bY+1))))
	if gM != 0 {
		goto cN
	}
	am = aH
	aJ = d
	u = d
	r = 0
	goto m
co:
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = 48
	bK = gC
	goto cp
cO:
	E = 1
	F = S
	G = 0
	goto e
cP:
	d7 = 1
	d8 = bL<<(uint(d7)%32) | d7
	d9 = Fn931(m, S, d8)
	a = m.M
	if d9 != 0 {
		d1 = bS
		S = d9
		bL = d8
		goto cq
	}
	goto cO
cs:
	hl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = hl + base.I64_extend_i32_s(d2-d3)
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ff == 0 {
		goto cQ
	}
	if ff <= ck {
		bO = d2
		d4 = d3
		goto cR
	}
cQ:
	bN = Fn1687(m, l0)
	a = m.M
	if -1 < bN {
		goto cS
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bO = gF
	d4 = gG
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ck + base.I64_extend_i32_s(d4-bO)
	d6 = -1
cT:
	bR = d6
	goto ct
cS:
	fg = ck + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fh == 0 {
		bQ = bP
		goto Q
	}
	fi = fh - fg
	if base.I64_extend_i32_s(bP-aj) <= fi {
		bQ = bP
		goto Q
	}
	bQ = aj + base.I32_wrap_i64(fi)
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bQ
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fg + base.I64_extend_i32_s(d5-aj)
	if uint32(d5) < uint32(aj) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aj+-1))) = uint8(bN)
cU:
	d6 = bN
	goto cT
cu:
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(bR)
	bS = aG + 1
	if bL != bS {
		aG = bS
		goto cr
	}
	goto cP
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bZ == gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ + 1
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ek = gO
cW:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ek+1))))
	if gR != 0 {
		goto P
	}
	aI = 0
	am = aI
	aJ = aI
	u = aI
	r = aI
	goto m
cL:
	hm = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cl = hm + base.I64_extend_i32_s(ea-eb)
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fj == 0 {
		goto cX
	}
	if fj <= cl {
		bV = ea
		ec = eb
		goto cY
	}
cX:
	bU = Fn1687(m, l0)
	a = m.M
	if -1 < bU {
		goto cZ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bV = gK
	ec = gL
cY:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bV
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cl + base.I64_extend_i32_s(ec-bV)
	ee = -1
c0:
	bY = ee
	goto cM
cZ:
	fk = cl + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fl == 0 {
		bX = bW
		goto R
	}
	fm = fl - fk
	if base.I64_extend_i32_s(bW-ak) <= fm {
		bX = bW
		goto R
	}
	bX = ak + base.I32_wrap_i64(fm)
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bX
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fk + base.I64_extend_i32_s(ed-ak)
	if uint32(ed) < uint32(ak) {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(ak+-1))) = uint8(bU)
c1:
	ee = bU
	goto c0
cN:
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(bY)
	aH = aH + 1
	goto cK
cV:
	hn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = hn + base.I64_extend_i32_s(ef-eg)
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fn == 0 {
		goto c2
	}
	if fn <= cm {
		b1 = ef
		eh = eg
		goto c3
	}
c2:
	b0 = Fn1687(m, l0)
	a = m.M
	if -1 < b0 {
		goto c4
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b1 = gP
	eh = gQ
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cm + base.I64_extend_i32_s(eh-b1)
	ej = -1
c5:
	ek = ej
	goto cW
c4:
	fo = cm + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if fp == 0 {
		b3 = b2
		goto S
	}
	fq = fp - fo
	if base.I64_extend_i32_s(b2-al) <= fq {
		b3 = b2
		goto S
	}
	b3 = al + base.I32_wrap_i64(fq)
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b3
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fo + base.I64_extend_i32_s(ei-al)
	if uint32(ei) < uint32(al) {
		goto c6
	}
	*(*uint8)(unsafe.Add(a, uint32(al+-1))) = uint8(b0)
c6:
	ej = b0
	goto c5
cm:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(u+am))) = uint8(gT)
	h = u
	i = r
	j = af
	goto a
ah:
	eq = k
	goto ai
s:
	goto ae
ad:
	eu = 16
	ev = 32 - base.I32_clz(int32(uint32(b8+65543)>>(uint(eu)%32))+-1)
	ew = ev & 65535 << 2
	gX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(aK+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ev)&65535)%64))<<(uint(eu)%32)+-4))) = gX
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[67]))) = aK
	goto s
t:
	goto ag
af:
	eA = 16
	eB = 32 - base.I32_clz(int32(uint32(b9+65543)>>(uint(eA)%32))+-1)
	eC = eB & 65535 << 2
	gZ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(aL+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eB)&65535)%64))<<(uint(eA)%32)+-4))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[67]))) = aL
	goto t
}
func Fn1815(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, c, a, e, f, g int32
	var h int64
	_ = e
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = Fn1086(m, 33554496, a)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	h = *(*int64)(unsafe.Add(b, uint32(a)))
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	g = base.I32_div_s(f, int32(1000000))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(h), float64(1000)), base.F64_convert_i32_s(g))
	m.G0 = a + c
	return
}
