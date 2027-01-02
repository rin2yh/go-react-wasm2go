package p196

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p195"
	"unsafe"
)

func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, ay, u, d, h, az, i, o, aA, v, w, x, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, y, j, aZ, k, p, a0, z, A, B, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, C, D, e, bb, bc, bd, E int32
	var be, bf, bg, bh, bi, bj, F, f, bk, bl, bm, G, bn, bo, bp, l int32
	var n, H, I, bq, br, bs, bt, bu, bv, J, K, g, bw, bx, by, L int32
	var bz, bA, bB int32
	var c, bC, bD, bE, bF, bG, bH, q, r, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, N, b2, b3 int64
	var b4, b5, O, P, Q, b6, b7, b8, b9, ca, R, cb, cc, cd, ce, cf int64
	var cg, ch, S, T, U, V, W, X, ci, cj, Y, Z, ck, cl, cm, cn int64
	var aa, co, cp, cq, cr, ab, ac, cs, ct, cu, cv, ad, ae, cw, cx, af int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ag, ah, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, s, ai, aj, cV, cW, cX, cY int64
	var cZ, ak, c0, c1, c2, c3, c4, c5, c6, c7, c8, al, am, c9, da, db int64
	var dc, dd, de, df, dg, dh, an int64
	var di, dj, ao, ap, dk, dl, aq, ar, dm, dn, as, at, do, dp, dq, au float64
	var dr, ds, t, dt, du, av, dv float64
	aw = m.G0
	b = aw - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+1152)) < 131073 {
		goto e
	}
	Fn8678(m, b+1152)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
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
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bD
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bE == 7 {
		goto j
	}
	h = u
k:
	if h == 0 {
		i = u
		goto l
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = az
l:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	v = d + aA
	w = o & 65535
	x = w << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bF
	dj = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = dj
m:
	q = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = r
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bN
	Fn9876(m, b+3200, b+848, b+832, b+816, b+800)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	Fn10157(m, b+1136, b+784, 3152, 6162432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	Fn10157(m, b+1120, b+768, 139696, 6162504)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	aF = Fn10129(m, b+752, 98904, 14)
	a = m.M
	if aF == 0 {
		goto b
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	Fn10157(m, b+1104, b+736, 3152, 6162576)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	Fn10157(m, b+1088, b+720, 129200, 6162648)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	Fn10157(m, b+1072, b+704, 183536, 6162720)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	Fn990(m, b+3200, b, b+688)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(N+-1) {
		goto n
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto g
	}
b:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	m.G0 = b + 3216
	return
a:
	return
j:
	h = base.I32_trunc_sat_f64_u(di)
	goto k
f:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	Fn9162(m, b+3200, b+864, 872088, 6162360)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto m
g:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b5
	Fn10157(m, b+3200, b+656, 3152, 6162792)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	Fn10157(m, b+3200, b+640, 459608, 6162864)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b6
	if base.I32_wrap_i64(Q) != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aN = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dk))))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aN)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = 4611686018427387904
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = R
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cb != R {
		goto q
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_ge(dl, float64(2)) != 0 {
		goto h
	}
	goto b
n:
	if N == 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	aK = Fn10003(m, b+672)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto g
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b8
	Fn9872(m, b+3200, b+624)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ca
	goto p
h:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	Fn10157(m, b+3200, b+576, 3152, 6162936)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	Fn10157(m, b+3200, b+560, 459608, 6163008)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	Fn9878(m, b+1056, b+544, b+528)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cj
	Fn10157(m, b+3200, b+512, 139696, 6163080)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	aV = Fn10129(m, b+496, 102208, 10)
	a = m.M
	if aV == 0 {
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	Fn976(m, b+3200, b, b+480, b+464)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(aa+-1) {
		goto r
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto c
	}
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a4 != 72 {
		goto s
	}
	do = *(*float64)(unsafe.Add(a, uint32(l4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(do))+12))
	if a5 == 0 {
		goto t
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	Fn10157(m, b+3200, b+224, 111680, 6163296)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cC
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dp
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	Fn10157(m, b+1008, b+208, 128032, 6163368)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if a8 == 5 {
		C = 7
		au = float64(0)
		goto u
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	Fn10157(m, b+3200, b+192, 128032, 6163440)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3208)))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	C = ba
	au = dq
u:
	D = 5
	Fn9120(m, b+992, D)
	a = m.M
	dr = *(*float64)(unsafe.Add(a, uint32(b)+992))
	e = d + base.I32_trunc_sat_f64_u(dr)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(C)
	bb = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bb)
	bc = 1987
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(bc)
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4695963928293801984
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694394993920442368
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ag
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ag
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if E != 0 {
		goto v
	}
	be = Fn10115(m, 898544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(be)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	cH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	Fn9394(m, b+3200, b+176, 2616504, b+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
w:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	Fn9870(m, b+3200, b+144, b+128, b+112)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
q:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	aP = Fn10149(m, b+608, b+592)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if 1 < uint32(aP) {
		goto b
	}
	goto h
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	Fn10157(m, b+3200, b+432, 183536, 6163152)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ab
	y = 0
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto x
	}
	j = y
y:
	if j == 0 {
		k = y
		goto z
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aZ
z:
	if k == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[4])))
	if int32(uint32(p)>>16) != k {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	z = d + a0
	A = p & 65535
	B = A << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ct
	dn = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = dn
A:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ae
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	Fn988(m, b+3200, b+400, b+384)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(af+-1) {
		goto B
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto d
	}
	goto b
r:
	if aa == 0 {
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	aX = Fn10003(m, b+448)
	a = m.M
	if aX != 0 {
		goto d
	}
	goto c
x:
	j = base.I32_trunc_sat_f64_u(dm)
	goto y
i:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	Fn9162(m, b+3200, b+416, 455248, 6163224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto A
B:
	if af == 0 {
		goto b
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	a3 = Fn10003(m, b+368)
	a = m.M
	if a3 == 0 {
		goto b
	}
	goto d
s:
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c4
	Fn10157(m, b+976, b+352, 111680, 6327960)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c6
	Fn10157(m, b+3200, b+336, 128032, 6328032)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+3208))
	if bt == 5 {
		J = 7
		av = float64(0)
		goto C
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c8
	Fn10157(m, b+3200, b+320, 128032, 6328104)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3208)))
	du = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	J = bv
	av = du
C:
	K = 5
	Fn9120(m, b+960, K)
	a = m.M
	dv = *(*float64)(unsafe.Add(a, uint32(b)+960))
	g = d + base.I32_trunc_sat_f64_u(dv)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(J)
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bw)
	bx = 1987
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bx)
	by = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4695963928293801984
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694394993920442368
	al = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = al
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = al
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	if L != 0 {
		goto D
	}
	bz = Fn10115(m, 911096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bz)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = db
	Fn9394(m, b+3200, b+304, 6163656, b+288)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
E:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = de
	Fn9870(m, b+3200, b+272, b+256, b+240)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
t:
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cR
	Fn10157(m, b+1040, b+96, 128032, 6163512)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bi != 5 {
		goto F
	}
	s = 7
	t = float64(0)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = t
	F = 5
	Fn9120(m, b+1008, F)
	a = m.M
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	f = d + base.I32_trunc_sat_f64_u(dt)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(s)
	bk = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bk)
	bl = 1987
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(bl)
	bm = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4695963928293801984
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694394993920442368
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ai
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if G != 0 {
		goto H
	}
	bn = Fn10115(m, 898600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bn)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cX
	Fn9394(m, b+3200, b+64, 2616576, b+48)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
I:
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	l = Fn10049(m, bp, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	H = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	Fn10109(m, l, I, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l)
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c0
	Fn9301(m, b+3200, b+H, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(E)
	goto w
F:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	Fn10157(m, b+1024, b+80, 128032, 6163584)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	s = cU
	t = ds
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(G)
	goto I
D:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(L)
	goto E
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var a2, b, a3, a4, S, A, d, a5, T, a6, a7, e, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj int32
	var h, U, V, s, W, X, t, Y, Z, u, bk, bl, B, bm, aa, bn int64
	var bo, bp, bq, br, ab, bs, ac, bt, bu, v, ad, ae, af, ag, bv, C int64
	var f, ah, ai, aj, bw, D, ak, al, am, bx, E, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, w, an, ao, ap, aq, bH, F, ar, as, at, bI, G int64
	var au, av, aw, ax, bJ, H, bK, bL, bM, bN, bO, bP, bQ, bR, bS, x int64
	var ay, az, aA, aB, bT, I, aC, aD, aE, bU, J, aF, aG, aH, bV, K int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, y, aI, aJ, aK, aL, b5, L int64
	var aM, aN, aO, b6, N, aP, aQ, aR, b7, O, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, z, aS, aT, aU, aV, ch, P, aW, aX, aY, ci, Q, aZ int64
	var a0, a1, cj, R, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, g, i, j, k, cx, cy, cz, cA, cB, l, c, cC, n, o, cD float64
	var p, cE, q, cF, r float64
	a2 = m.G0
	b = a2 - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a3-(b+864)) < 131073 {
		goto q
	}
	Fn8678(m, b+864)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
q:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(U) != 0 {
		s = U
		goto G
	}
	V = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	s = V
G:
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(W) != 0 {
		t = W
		goto H
	}
	X = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	t = X
H:
	Y = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if base.I32_wrap_i64(Y) == 0 {
		goto I
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l8)))
	u = Y
	g = cw
J:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bl
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l6)))
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	S = 6
	Fn9120(m, b+816, S)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+816))
	d = A + base.I32_trunc_sat_f64_u(cx)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(B)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(s)
	bm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682188353267826688
	cy = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cy
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = j
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if T != 0 {
		goto K
	}
	a6 = Fn10115(m, 190400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a6)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	Fn9394(m, b+768, b+392, 2177016, b+376)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
L:
	e = A + l1
	cz = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cz
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = br
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	bs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	Fn10157(m, b+768, b+360, 108440, 2811984)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cA
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bt
	cB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	Fn10157(m, b+768, b+344, 136208, 2812056)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	l = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+776))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto b
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto M
	}
	af = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(af) {
		goto N
	}
	ag = af
O:
	C = ag
r:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	c = *(*float64)(unsafe.Add(a, uint32(b)+848))
	f = *(*int64)(unsafe.Add(a, uint32(b)+856))
	ah = f + -1
	if 3 < uint64(ah) {
		goto c
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto P
	}
	ai = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ai) {
		goto Q
	}
	aj = ai
R:
	D = aj
s:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -536561674218480
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = D
	ak = s + -1
	if 3 < uint64(ak) {
		goto d
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto S
	}
	al = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(al) {
		goto T
	}
	am = al
U:
	E = am
t:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	Fn9895(m, b+768, b+328, b+312, b+296, 5, b+696)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	cC = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cC
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	Fn10157(m, b+768, b+280, 130592, 2812128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	n = *(*float64)(unsafe.Add(a, uint32(b)+768))
	an = *(*int64)(unsafe.Add(a, uint32(b)+776))
	ao = an + -1
	if 3 < uint64(ao) {
		goto e
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto V
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto W
	}
	aq = ap
X:
	F = aq
u:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	ar = f + -1
	if 3 < uint64(ar) {
		goto f
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Y
	}
	as = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(as) {
		goto Z
	}
	at = as
aa:
	G = at
v:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = G
	o = *(*float64)(unsafe.Add(a, uint32(l5)))
	au = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto g
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ab
	}
	aw = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(aw) {
		goto ac
	}
	ax = aw
ad:
	H = ax
w:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	bK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	Fn9895(m, b+768, b+264, b+248, b+232, 5, b+624)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bQ
	cD = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cD
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	Fn10157(m, b+768, b+216, 127936, 2812200)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	p = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+776))
	az = ay + -1
	if 3 < uint64(az) {
		goto h
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ae
	}
	aA = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aA) {
		goto af
	}
	aB = aA
ag:
	I = aB
x:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	aC = f + -1
	if 3 < uint64(aC) {
		goto i
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ah
	}
	aD = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aD) {
		goto ai
	}
	aE = aD
aj:
	J = aE
y:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	aF = t + -1
	if 3 < uint64(aF) {
		goto j
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ak
	}
	aG = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aG) {
		goto al
	}
	aH = aG
am:
	K = aH
z:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	bW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b1
	Fn9895(m, b+768, b+200, b+184, b+168, 5, b+552)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b2
	cE = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cE
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	Fn10157(m, b+768, b+152, 135176, 2812272)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = y
	q = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+776))
	aJ = aI + -1
	if 3 < uint64(aJ) {
		goto k
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto an
	}
	aK = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aK) {
		goto ao
	}
	aL = aK
ap:
	L = aL
A:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = L
	aM = f + -1
	if 3 < uint64(aM) {
		goto l
	}
	switch base.I32_wrap_i64(aM) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aq
	}
	aN = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aN) {
		goto ar
	}
	aO = aN
as:
	N = aO
B:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	aP = B + -1
	if 3 < uint64(aP) {
		goto m
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto at
	}
	aQ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aQ) {
		goto au
	}
	aR = aQ
av:
	O = aR
C:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	Fn9895(m, b+768, b+136, b+120, b+104, 5, b+480)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ce
	cF = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cF
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	Fn10157(m, b+768, b+88, 127960, 2812344)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	r = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto n
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aw
	}
	aU = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aU) {
		goto ax
	}
	aV = aU
ay:
	P = aV
D:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	aW = f + -1
	if 3 < uint64(aW) {
		goto o
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto az
	}
	aX = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aX) {
		goto aA
	}
	aY = aX
aB:
	Q = aY
E:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674226728
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Q
	aZ = u + -1
	if 3 < uint64(aZ) {
		goto p
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aC
	}
	a0 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a0) {
		goto aD
	}
	a1 = a0
aE:
	R = a1
F:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = R
	ck = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	Fn9895(m, b+768, b+72, b+56, b+40, 5, b+408)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj == 0 {
		goto aF
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	Fn10004(m, l0, b+24, b+8)
	a = m.M
aG:
	m.G0 = b + 2912
	return
a:
	return
I:
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	u = Z
	g = float64(0)
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(T)
	goto L
b:
	C = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
M:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aH
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto b
	}
aH:
	bv = Fn9997(m, l)
	a = m.M
	C = bv
	goto r
N:
	ag = 9221120237041090560
	goto O
c:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
P:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aI
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
aI:
	bw = Fn9997(m, c)
	a = m.M
	D = bw
	goto s
Q:
	aj = 9221120237041090560
	goto R
d:
	E = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
S:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aJ
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
aJ:
	bx = Fn9997(m, k)
	a = m.M
	E = bx
	goto t
T:
	am = 9221120237041090560
	goto U
e:
	F = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto u
V:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto e
	}
aK:
	bH = Fn9997(m, n)
	a = m.M
	F = bH
	goto u
W:
	aq = 9221120237041090560
	goto X
f:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
Y:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aL:
	bI = Fn9997(m, c)
	a = m.M
	G = bI
	goto v
Z:
	at = 9221120237041090560
	goto aa
g:
	H = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
ab:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
aM:
	bJ = Fn9997(m, o)
	a = m.M
	H = bJ
	goto w
ac:
	ax = 9221120237041090560
	goto ad
h:
	I = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ae:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto h
	}
aN:
	bT = Fn9997(m, p)
	a = m.M
	I = bT
	goto x
af:
	aB = 9221120237041090560
	goto ag
i:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
ah:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aO:
	bU = Fn9997(m, c)
	a = m.M
	J = bU
	goto y
ai:
	aE = 9221120237041090560
	goto aj
j:
	K = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto z
ak:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto j
	}
aP:
	bV = Fn9997(m, j)
	a = m.M
	K = bV
	goto z
al:
	aH = 9221120237041090560
	goto am
k:
	L = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto A
an:
	if base.F64_ge(q, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto k
	}
aQ:
	b5 = Fn9997(m, q)
	a = m.M
	L = b5
	goto A
ao:
	aL = 9221120237041090560
	goto ap
l:
	N = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto B
aq:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aR:
	b6 = Fn9997(m, c)
	a = m.M
	N = b6
	goto B
ar:
	aO = 9221120237041090560
	goto as
m:
	O = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto C
at:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aS:
	b7 = Fn9997(m, i)
	a = m.M
	O = b7
	goto C
au:
	aR = 9221120237041090560
	goto av
n:
	P = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto D
aw:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
aT:
	ch = Fn9997(m, r)
	a = m.M
	P = ch
	goto D
ax:
	aV = 9221120237041090560
	goto ay
o:
	Q = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto E
az:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto o
	}
aU:
	ci = Fn9997(m, c)
	a = m.M
	Q = ci
	goto E
aA:
	aY = 9221120237041090560
	goto aB
p:
	R = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto F
aC:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto p
	}
aV:
	cj = Fn9997(m, g)
	a = m.M
	R = cj
	goto F
aD:
	a1 = 9221120237041090560
	goto aE
aF:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	goto aG
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, b, aL, aM, aN, d, e, c, aO, aP, aQ, k, l, aR, aS, aT int32
	var aU, aV, aW, n, aX, o, g, aY, p, aZ, a0, a1, a2, q, a3, a4 int32
	var a5, a6, a7, a8, r, a9, ba, bb, s, bc, t, u, v, h, bd, w int32
	var be, bf, bg, bh, x, bi, bj, bk, y, bl, bm, bn, z, A, bo, bp int32
	var bq, B, C, br, bs, bt, bu, D, bv, bw, bx, E, by, bz, bA, bB int32
	var F, bC, bD, bE, bF, bG, bH, bI, G, bJ, H, i, bK, I, bL, bM int32
	var bN, bO, bP, j, bQ, bR, J, bS, bT int32
	var f, bU, bV, K, bW, bX, L, bY, bZ, N, O, P, Q, b0, b1, b2 int64
	var b3, R, b4, b5, b6, S, b7, b8, T, U, b9, ca, V, W, cb, cc int64
	var X, Y, cd, ce, Z, aa, cf, cg, ab, ac, ch, ci, ad, ae, cj, ck int64
	var cl, af, cm, cn, ag, ah, co, cp, ai, aj, cq, cr, ak, al, cs, ct int64
	var am, an, cu, cv, ao, ap, cw, cx, aq, ar, cy, cz, as, at, cA, cB int64
	var au, av, cC, cD, aw, ax, cE, cF, ay, cG, cH, cI, cJ, az, aA, aB int64
	var aC, cK, cL, cM, cN, aD, cO, cP, cQ, cR, cS, cT, cU, aE, cV, cW int64
	var aF, aG, cX, cY, aH, aI, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, aJ, c7, c8, c9, da float64
	aK = m.G0
	b = aK - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+1408)) < 131073 {
		goto e
	}
	Fn8678(m, b+1408)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bV
	Fn10157(m, b+1392, b+896, 97528, 4589880)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if d|128 != 195 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	c = e + base.I32_trunc_sat_f64_u(c4)
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aO + -11 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 14:
		goto q
	case 16:
		goto r
	case 17:
		goto s
	}
a:
	Fn2986(m, l0, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
d:
	m.G0 = b + 3456
	return
c:
	return
b:
	Fn9120(m, b+1360, 2)
	a = m.M
	da = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	j = e + base.I32_trunc_sat_f64_u(da)
	bQ = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bQ)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693366194634227712
	bR = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bR)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if J != 0 {
		goto t
	}
	bS = Fn10115(m, 608216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bS)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	Fn9394(m, b+976, b+160, 2363496, b+144)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
u:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto d
v:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aG
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	aH = 4681525897512091648
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	bO = Fn10130(m, b+192, b+176)
	a = m.M
	if bO != 0 {
		goto b
	}
	goto a
w:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aE
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cW
	aF = 4681835959791124480
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	bN = Fn10130(m, b+656, b+640)
	a = m.M
	if bN == 0 {
		goto a
	}
	goto b
f:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cU
	goto d
x:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(w)
	goto f
y:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cJ
	Fn10157(m, b+1360, b+400, 171392, 4590240)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	Fn10157(m, b+976, b+384, 97528, 4590312)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	bG = Fn10129(m, b+368, 102208, 10)
	a = m.M
	if bG == 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cL
	Fn10157(m, b+1344, b+352, 368, 4590384)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cN
	bI = Fn10129(m, b+336, 48112, 5)
	a = m.M
	if bI == 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	G = e + l1
	c8 = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[11]))))
	H = 2
	Fn9120(m, b+1312, H)
	a = m.M
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	i = e + base.I32_trunc_sat_f64_u(c9)
	bK = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bK)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bJ)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = c8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if I != 0 {
		goto z
	}
	bL = Fn10115(m, 608152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bL)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	Fn9394(m, b+976, b+320, 2363352, b+304)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
A:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
	goto d
g:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	goto d
B:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto g
m:
	if d != 195 {
		goto C
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = bA
D:
	switch F&65535 + -84 {
	case 0:
		goto E
	default:
		goto a
	case 2:
		goto F
	}
j:
	if d != 195 {
		goto G
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = bw
H:
	if E != 84 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cz
	as = 4682157017186435072
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ar
	by = Fn10130(m, b+816, b+800)
	a = m.M
	if by != 0 {
		goto b
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = at
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cB
	au = 4682158666453876736
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
	bz = Fn10130(m, b+784, b+768)
	a = m.M
	if bz != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto I
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = bt
J:
	if D != 84 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ap
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cx
	aq = 4682140524512018432
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ap
	bv = Fn10130(m, b+752, b+736)
	a = m.M
	if bv != 0 {
		goto b
	}
	goto a
o:
	if d != 195 {
		goto K
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = bp
L:
	C = B & 65535
	if C == 83 {
		goto M
	}
	if C != 78 {
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ct
	am = 4681821116384149504
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	br = Fn10130(m, b+688, b+672)
	a = m.M
	if br != 0 {
		goto b
	}
	goto a
r:
	if d != 195 {
		goto N
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = bm
O:
	A = z & 65535
	if A == 83 {
		goto w
	}
	if A != 78 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	ak = 4681833760767868928
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	bo = Fn10130(m, b+624, b+608)
	a = m.M
	if bo != 0 {
		goto b
	}
	goto a
q:
	if d != 195 {
		goto P
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = bj
Q:
	if y != 78 {
		goto a
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ah
	co = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	ai = 4681813419802755072
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bl = Fn10130(m, b+592, b+576)
	a = m.M
	if bl != 0 {
		goto b
	}
	goto a
s:
	if d != 195 {
		goto R
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = bg
S:
	if x != 66 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = af
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cn
	ag = 4681521499465580544
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	bi = Fn10130(m, b+560, b+544)
	a = m.M
	if bi != 0 {
		goto b
	}
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(l1)
	t = e + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[11]))))
	aJ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = base.I64_extend_i32_u(u) & 255
	v = 2
	Fn9120(m, b+1328, v)
	a = m.M
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	h = e + base.I32_trunc_sat_f64_u(c7)
	bd = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if w != 0 {
		goto x
	}
	be = Fn10115(m, 608184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(be)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ae
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	Fn9394(m, b+976, b+464, 2363424, b+448)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	goto f
i:
	if d != 195 {
		goto T
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = ba
U:
	if s != 84 {
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ci
	ad = 4682136676221321216
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	bc = Fn10130(m, b+528, b+512)
	a = m.M
	if bc == 0 {
		goto a
	}
	goto h
n:
	if d != 195 {
		goto V
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = a7
W:
	if r != 65 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ab = 4681456628279541760
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	a9 = Fn10130(m, b+496, b+480)
	a = m.M
	if a9 != 0 {
		goto h
	}
	goto a
k:
	if d != 195 {
		goto X
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	q = a1
Y:
	if q != 84 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = S
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b8
	T = 4682298304430604288
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	a3 = Fn10130(m, b+432, b+416)
	a = m.M
	if a3 != 0 {
		goto y
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = U
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	V = 4682145472314343424
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	a4 = Fn10130(m, b+288, b+272)
	a = m.M
	if a4 != 0 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = W
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	X = 4682148770849226752
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	a5 = Fn10130(m, b+256, b+240)
	a = m.M
	if a5 != 0 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Y
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ce
	Z = 4682150420116668416
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	a6 = Fn10130(m, b+224, b+208)
	a = m.M
	if a6 != 0 {
		goto b
	}
	goto a
p:
	if d != 195 {
		goto Z
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = aP
aa:
	l = k & 65535
	if l == 66 {
		goto v
	}
	if l != 71 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = K
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	L = 4681811220779499520
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	aR = Fn10130(m, b+128, b+112)
	a = m.M
	if aR == 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	Fn10157(m, b+1360, b+96, 111736, 4589952)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn10157(m, b+976, b+80, 97528, 4590024)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	aU = Fn10129(m, b+64, 102208, 10)
	a = m.M
	if aU == 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	Fn10157(m, b+1344, b+48, 368, 4590096)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	aW = Fn10129(m, b+32, 48112, 5)
	a = m.M
	if aW == 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	n = e + l1
	c5 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))))
	o = 2
	Fn9120(m, b+1312, o)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	g = e + base.I32_trunc_sat_f64_u(c6)
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = c5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if p != 0 {
		goto B
	}
	aZ = Fn10115(m, 607992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aZ)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	Fn9394(m, b+976, b+16, 2363064, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	goto g
Z:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = aQ
	goto aa
X:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = a2
	goto Y
V:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = a8
	goto W
T:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = bb
	goto U
R:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = bh
	goto S
P:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = bk
	goto Q
N:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = bn
	goto O
K:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	B = bq
	goto L
M:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = an
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	ao = 4681824414919032832
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	bs = Fn10130(m, b+720, b+704)
	a = m.M
	if bs != 0 {
		goto b
	}
	goto a
I:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = bu
	goto J
G:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = bx
	goto H
C:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	F = bB
	goto D
F:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ax
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cF
	ay = 4681859049535307776
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ax
	bD = Fn10130(m, b+880, b+864)
	a = m.M
	if bD != 0 {
		goto b
	}
	goto a
E:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = av
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	aw = 4682153718651551744
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	bC = Fn10130(m, b+848, b+832)
	a = m.M
	if bC != 0 {
		goto b
	}
	goto a
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(I)
	goto A
t:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(J)
	goto u
}
func Fn3170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bb, b, bc, bd, be, c, f, e, g, bf, h, C, bg, T, U, V int32
	var bh, bi, W, i, bj, j, D, bk, X, Y, Z, bl, bm, aa, k, bn int32
	var l, E, bo, ab, ac, ad, bp, bq, n, ae, br, bs, o, bt, p, F int32
	var bu, af, ag, ah, bv, bw, bx, by, bz, q, bA, r, G, bB, ai, aj int32
	var ak, bC, bD, al, s, bE, t, H, bF, am, an, ao, bG, bH, bI, ap int32
	var u, bJ, v, I, bK, aq, ar, as, bL, bM, bN, bO, at, bP, au, J int32
	var bQ, bR, av, w, bS, x, K, bT, aw, ax, ay, bU, bV, az, y, bW int32
	var z, L, bX, aA, aB, aC, bY, bZ, aD, A, b0, B, N, b1, aE, aF int32
	var aG, b2, b3, b4, b5, b6 int32
	var d, aH, b7, b8, b9, ca, aI, aJ, cb, cc, aK, cd, ce, cf, cg, aL int64
	var aM, ch, ci, cj, ck, cl, cm, aN, cn, aO, aP, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aQ, aR, aS, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, aT, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, aU, aV, O, cY, cZ, c0, c1, c2, c3, c4, aW, aX, c5 int64
	var c6, aY, c7, aZ, a0, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, a1, a2, dk, dl, dm, dn, do, dp, P, Q, a3, a4, dq, dr, ds int64
	var dt, du, dv, R, S, a5, a6, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, a7, a8 float64
	var dO, dP, dQ, a9, ba, dR, dS, dT, dU, dV, dW float64
	bb = m.G0
	b = bb - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bc-(b+832)) < 131073 {
		goto e
	}
	Fn8678(m, b+832)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	d = 0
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
	be = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	e = c + f
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dA
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto q
	}
	Fn10056(m, f)
	a = m.M
q:
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto r
	}
	g = 0
s:
	if g == 0 {
		h = be
		goto t
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bf
t:
	if h == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[15])))
	if int32(uint32(C)>>16) != h {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + bg
	U = C & 65535
	V = U << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	dC = *(*float64)(unsafe.Add(a, uint32(T+V+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dC
u:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cc
	Fn9881(m, b+816, b+608, b+592)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dD
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < 3 {
		goto v
	}
	Fn10056(m, f)
	a = m.M
v:
	W = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto w
	}
	i = W
x:
	if i == 0 {
		j = W
		goto y
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bj
y:
	if j == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(D)>>16) != j {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	X = c + bk
	Y = D & 65535
	Z = Y << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ce
	dF = *(*float64)(unsafe.Add(a, uint32(X+Z+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dF
z:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	Fn10157(m, b+768, b+560, 263400, 3142752)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	aa = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto A
	}
	k = aa
B:
	if k == 0 {
		l = aa
		goto C
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bn
C:
	if l == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[17])))
	if int32(uint32(E)>>16) != l {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ab = c + bo
	ac = E & 65535
	ad = ac << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	dH = *(*float64)(unsafe.Add(a, uint32(ab+ad+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dH
D:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aN
	cn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	if base.I32_wrap_i64(aN) == 0 {
		goto E
	}
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aO
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aP
	co = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	Fn9166(m, b+688, b+528, 263400, b+512, 3142896, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ct
	n = 0
	ae = Fn10106(m, n, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ae))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(ae)
	br = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if br == n {
		goto F
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cx
	Fn9166(m, b+752, b+496, 135176, b+480, 3142968, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cz
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto G
	}
	o = 0
H:
	if o == 0 {
		p = n
		goto I
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bt
I:
	if p == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[18])))
	if int32(uint32(F)>>16) != p {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	af = c + bu
	ag = F & 65535
	ah = ag << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	dJ = *(*float64)(unsafe.Add(a, uint32(af+ah+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dJ
J:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aQ
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[19]))
	by = Fn10113(m, bx+1756, f)
	a = m.M
	aS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(by)
	cE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	Fn9870(m, b+688, b+448, b+432, b+416)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto K
	}
	q = 0
L:
	if q == 0 {
		r = bw
		goto M
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bA
M:
	if r == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[20])))
	if int32(uint32(G)>>16) != r {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + bB
	aj = G & 65535
	ak = aj << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cK
	dL = *(*float64)(unsafe.Add(a, uint32(ai+ak+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dL
N:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aT
	cN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
	if base.I32_wrap_i64(aT) == 0 {
		goto O
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cR
	Fn9166(m, b+688, b+384, 263400, b+368, 3143976, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	al = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto P
	}
	s = al
Q:
	if s == 0 {
		t = al
		goto R
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bE
R:
	if t == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[21])))
	if int32(uint32(H)>>16) != t {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	am = c + bF
	an = H & 65535
	ao = an << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cV
	dN = *(*float64)(unsafe.Add(a, uint32(am+ao+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dN
S:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	Fn10157(m, b+688, b+336, 263400, 3144120)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	cY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cY
	if 1 < uint64(O+-1) {
		goto T
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto d
	}
b:
	az = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto U
	}
	y = az
V:
	if y == 0 {
		z = az
		goto W
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bW
W:
	if z == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[22])))
	if int32(uint32(L)>>16) != z {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aA = c + bX
	aB = L & 65535
	aC = aB << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dn
	dU = *(*float64)(unsafe.Add(a, uint32(aA+aC+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dU
X:
	P = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	a3 = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn9870(m, b+688, b+112, b+96, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aD = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ds == 7 {
		goto Y
	}
	A = aD
Z:
	if A == 0 {
		B = aD
		goto aa
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = b0
aa:
	if B == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[23])))
	if int32(uint32(N)>>16) != B {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aE = c + b1
	aF = N & 65535
	aG = aF << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dt
	dW = *(*float64)(unsafe.Add(a, uint32(aE+aG+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dW
n:
	R = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	a5 = 4681853551977168896
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		m.G0 = b + 2880
		return
	}
a:
	return
r:
	g = base.I32_trunc_sat_f64_u(dB)
	goto s
f:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	Fn9162(m, b+688, b+624, 244960, 3142608)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto u
w:
	i = base.I32_trunc_sat_f64_u(dE)
	goto x
g:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	Fn9162(m, b+688, b+576, 245536, 3142680)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto z
A:
	k = base.I32_trunc_sat_f64_u(dG)
	goto B
h:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cm
	Fn9162(m, b+688, b+544, 245536, 3142824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto D
O:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	o = base.I32_trunc_sat_f64_u(dI)
	goto H
i:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	Fn9162(m, b+688, b+464, 278368, 3143040)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto J
K:
	q = base.I32_trunc_sat_f64_u(dK)
	goto L
j:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cM
	Fn9162(m, b+688, b+400, 245536, 3143904)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto N
P:
	s = base.I32_trunc_sat_f64_u(dM)
	goto Q
k:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	Fn9162(m, b+688, b+352, 245536, 3144048)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto S
d:
	ap = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto ab
	}
	u = ap
ac:
	if u == 0 {
		v = ap
		goto ad
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bJ
ad:
	if v == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[24])))
	if int32(uint32(I)>>16) != v {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aq = c + bK
	ar = I & 65535
	as = ar << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c2
	dP = *(*float64)(unsafe.Add(a, uint32(aq+as+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dP
ae:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c6
	Fn9881(m, b+736, b+288, b+272)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(c+bN)))
	at = c + bO
	dQ = *(*float64)(unsafe.Add(a, uint32(at)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = dQ
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(at)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c7
	Fn10157(m, b+704, b+256, 245976, 3144264)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+704))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if a0 != 1 {
		goto af
	}
	if aZ != 1 {
		goto b
	}
	if base.F64_eq(a9, ba) != 0 {
		goto c
	}
	goto b
T:
	if O == 0 {
		goto d
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c0
	bI = Fn10003(m, b+320)
	a = m.M
	if bI != 0 {
		goto b
	}
	goto d
ab:
	u = base.I32_trunc_sat_f64_u(dO)
	goto ac
o:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	Fn9162(m, b+688, b+304, 264592, 3144192)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ae
c:
	av = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto ag
	}
	w = av
ah:
	if w == 0 {
		x = av
		goto ai
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bS
ai:
	if x == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[25])))
	if int32(uint32(K)>>16) != x {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aw = c + bT
	ax = K & 65535
	ay = ax << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dh
	dS = *(*float64)(unsafe.Add(a, uint32(aw+ay+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = dS
aj:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	Fn9881(m, b+688, b+160, b+144)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
af:
	au = base.I32_wrap_i64(aZ)
	J = base.I32_wrap_i64(a0)
	if J&-129 != 67 {
		goto ak
	}
	if au&-129 == 67 {
		goto al
	}
ak:
	if J != au {
		goto b
	}
	if J != 4 {
		goto am
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = db
	bQ = Fn10146(m, b+240, b+224)
	a = m.M
	if bQ == 0 {
		goto c
	}
	goto b
al:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	bR = Fn10130(m, b+208, b+192)
	a = m.M
	if bR == 0 {
		goto b
	}
	goto c
am:
	if base.I32_trunc_sat_f64_u(a9) == base.I32_trunc_sat_f64_u(ba) {
		goto c
	}
	goto b
ag:
	w = base.I32_trunc_sat_f64_u(dR)
	goto ah
p:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	Fn9162(m, b+688, b+176, 278472, 3144336)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto aj
U:
	y = base.I32_trunc_sat_f64_u(dT)
	goto V
l:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dp
	Fn9162(m, b+688, b+128, 268080, 3144408)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto X
Y:
	A = base.I32_trunc_sat_f64_u(dV)
	goto Z
m:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	Fn9162(m, b+688, b+64, 245008, 3144480)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn3271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aV, b, aW, aX, N, e, l, aY, n, s, aZ, O, P, Q, a0, a1 int32
	var a2, R, a3, a4, a5, a6, a7, S, t, c, T, a8, a9, U, ba, u int32
	var bb, bc, bd, V, be, bf, bg, bh, f, k, bi, W, bj, bk, X, v int32
	var bl, bm, bn, Y, bo, bp, bq, w, br, bs, bt, bu, Z, o, bv, p int32
	var x, bw, aa, ab, ac, bx, ad, y, by, bz, bA, bB, bC, bD, z, bE int32
	var bF, bG, bH, bI, bJ int32
	var d, bK, bL, bM, bN, A, bO, bP, bQ, bR, bS, ae, af, bT, q, ag int64
	var ah, bU, bV, ai, bW, bX, bY, bZ, aj, ak, b0, al, am, b1, b2, b3 int64
	var b4, g, b5, b6, b7, b8, h, an, ao, b9, ca, cb, cc, cd, ce, cf int64
	var ap, aq, ar, cg, as, ch, at, B, C, au, ci, cj, av, aw, D, ax int64
	var ck, cl, cm, cn, co, j, i, cp, E, ay, cq, F, az, aA, cr, cs int64
	var aB, aC, ct, cu, G, cv, aD, aE, r, H, cw, cx, cy, cz, cA, cB int64
	var cC, I, cD, cE, cF, J, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, aF, cR, cS, cT, cU, cV, aG, cW, cX, aH, aI, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, aJ, aK, c9, da, db, dc, dd, de, df int64
	var dg int64
	var dh, di, aL, aM, dj, aN, aO, dk, dl, aP, aQ, dm, dn, do, dp, dq float64
	var aR, dr, aS, K, ds, L, dt, aT, aU, du, dv, dw float64
	aV = m.G0
	b = aV - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+992)) < 131073 {
		goto p
	}
	Fn8678(m, b+992)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	d = 0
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
	N = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*float64)(unsafe.Add(a, uint32(l3)))
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bK == 7 {
		goto y
	}
	l = N
z:
	if l == 0 {
		n = N
		goto A
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = aY
A:
	if n == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(s)>>16) != n {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	O = e + aZ
	P = s & 65535
	Q = P << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bL
	di = *(*float64)(unsafe.Add(a, uint32(O+Q+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = di
B:
	A = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = A
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	if 1 < uint64(A+-1) {
		goto C
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto e
	}
D:
	R = e + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(R)+400)))
	dj = *(*float64)(unsafe.Add(a, uint32(R)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = af
	bT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	Fn10157(m, b+928, b+656, 431584, 4069320)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	Fn9870(m, b+960, b+640, b+624, b+608)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(ai+-1) {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto f
	}
F:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ak
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b0
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	am = ak & 4294967295
	if am == 72 {
		goto G
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	Fn9115(m, b+944, b+576)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b4
	Fn10116(m, b+560)
	a = m.M
G:
	dk = *(*float64)(unsafe.Add(a, uint32(b)+976))
	S = base.I32_trunc_sat_f64_u(dk)
	t = e + S
	c = 0
b:
	if am != 72 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if T <= c {
		goto g
	}
	if uint32(T) <= uint32(c) {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(a8) <= uint32(c) {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+a9+c<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = g
i:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ar
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cg
	if base.I32_wrap_i64(ar) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(S)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	Fn9424(m, b+896, b+496, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
J:
	f = c + 1
j:
	at = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = at
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	k = base.I32_wrap_i64(C)
	if uint32(k+-80) < 12 {
		F = B
		goto r
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+912))
	au = 0
	if k == 72 {
		j = au
		goto k
	}
	if k == 195 {
		j = au
		goto k
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	Fn9115(m, b+3040, b+480)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	Fn10116(m, b+464)
	a = m.M
	do = *(*float64)(unsafe.Add(a, uint32(b)+896))
	W = base.I32_trunc_sat_f64_u(do)
	D = *(*int64)(unsafe.Add(a, uint32(b)+904))
	ax = D & 4294967295
	if ax != 0 {
		goto K
	}
	if W == 0 {
		j = D
		goto k
	}
K:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cl
	Fn8912(m, b+3040, b+432)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	Fn9207(m, b+3040, b+416)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	w = base.B2i32(ax == 0) | base.B2i32(W != 0)
	r = co
	K = dp
	H = D
s:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = K
	if H != 0 {
		goto L
	}
	if w == 0 {
		goto M
	}
L:
	Fn10117(m)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cx
	Fn9116(m, b+3040, b+336)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
M:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cz
	Fn10157(m, b+3040, b+320, 130592, 4069392)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if bt != 1 {
		c = f
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	Fn10157(m, b+3040, b+304, 430904, 4069464)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Z = 0
	ds = *(*float64)(unsafe.Add(a, uint32(l3)))
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cC == 7 {
		goto N
	}
	o = Z
O:
	if o == 0 {
		p = Z
		goto P
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(e+o)+6)))
	p = bv
P:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	L = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if p == 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4069536+p<<2&28)))
	if int32(uint32(x)>>16) != p {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e+o)+12))
	aa = e + bw
	ab = x & 65535
	ac = ab << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cD
	dt = *(*float64)(unsafe.Add(a, uint32(aa+ac+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dt
Q:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = I
	aT = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if I != 1 {
		goto R
	}
	if J != 1 {
		c = f
		goto b
	}
	if base.F64_ne(L, aT) != 0 {
		c = f
		goto b
	}
l:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	Fn10157(m, b+3040, b+208, 130592, 4069608)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = aU
	if aF != 1 {
		goto u
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cR != 1 {
		goto u
	}
	du = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ge(aU, du) == 0 {
		c = f
		goto b
	}
S:
	if base.I32_wrap_i64(r) == 0 {
		goto T
	}
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aG
	cW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	aH = 4683710627116482560
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	Fn8916(m, b+848, b+160, b+144, 1628399304, 4069680)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	z = base.I32_wrap_i64(aI)
	if z == 58 {
		goto v
	}
	if z == 195 {
		goto v
	}
	if z != 67 {
		goto U
	}
v:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	Fn9281(m, b+832, b+128, b+112)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
w:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if bG != 58 {
		goto V
	}
	aJ = 4683710627116482560
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	db = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	Fn9241(m, b+3040, b+32, b+16, 1628399304, b, 1)
	a = m.M
	bH = m.ExcPending
	if bH == 0 {
		c = f
		goto b
	}
a:
	return
y:
	l = base.I32_trunc_sat_f64_u(dh)
	goto z
q:
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bN
	Fn9162(m, b+3040, b+688, 317016, 4069248)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
c:
	m.G0 = b + 3056
	return
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto W
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto c
C:
	if A == 0 {
		goto e
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	a1 = Fn10003(m, b+672)
	a = m.M
	if a1 != 0 {
		goto D
	}
	goto e
W:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto c
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto X
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	goto c
E:
	if ai == 0 {
		goto f
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	a5 = Fn10003(m, b+592)
	a = m.M
	if a5 != 0 {
		goto F
	}
	goto f
X:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto c
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aq
	goto i
g:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if cb != 0 {
		goto Y
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(dm) == 0 {
		goto Z
	}
Y:
	Fn10117(m)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	Fn9116(m, b+3040, b+512)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto aa
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto c
H:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b6
	Fn9207(m, b+3040, b+544)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b8
	dl = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = e + base.I32_trunc_sat_f64_u(dl)
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bb) < 3 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bc) <= 2 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+bd)+16))
	if h == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(h) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(ao+-1) {
		goto ac
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		f = c
		goto j
	}
	goto g
I:
	if g&4398046511104 != 0 {
		U = b + 3040
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
m:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	goto n
ab:
	if h&4398046511104 != 0 {
		V = b + 784
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto n
ac:
	if ao == 0 {
		f = c
		goto j
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ca
	be = Fn10003(m, b+528)
	a = m.M
	if be == 0 {
		f = c
		goto j
	}
	goto g
aa:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto c
x:
	w = 0
	r = aD
	K = aS
	H = aE
	goto s
o:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aD = cv
	aS = dr
	aE = G
	goto x
r:
	if k&-129 != 67 {
		goto ad
	}
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	Fn9060(m, b+3040, b+368, b+352)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	G = F
	goto o
k:
	if k != 72 {
		F = j
		goto r
	}
	X = base.I32_trunc_sat_f64_u(dn)
	v = e + X
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bl) < 2 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bm) < 2 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+bn)+8))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto ae
	}
	aD = 1
	aS = base.F64_reinterpret_i64(i)
	aE = j
	goto x
d:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(X)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	Fn9424(m, b+3040, b+448, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	G = j
	goto o
ae:
	if i&4398046511104 == 0 {
		goto af
	}
	Y = b + 3040
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	E = cp
	aR = dq
ag:
	if base.I32_wrap_i64(E) != 0 {
		w = 0
		r = E
		K = aR
		H = j
		goto s
	}
	goto d
af:
	E = int64(uint64(i)>>43) & 255
	aR = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ag
ad:
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	ct = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	Fn9878(m, b+3040, b+400, b+384)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	G = F
	goto o
N:
	o = base.I32_trunc_sat_f64_u(ds)
	goto O
t:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	Fn9162(m, b+3040, b+288, 430904, 4069536)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto Q
R:
	ad = base.I32_wrap_i64(J)
	y = base.I32_wrap_i64(I)
	if y&-129 != 67 {
		goto ah
	}
	if ad&-129 == 67 {
		goto ai
	}
ah:
	if y != ad {
		c = f
		goto b
	}
	if y == 4 {
		goto aj
	}
	if base.I32_trunc_sat_f64_u(L) == base.I32_trunc_sat_f64_u(aT) {
		goto l
	}
	c = f
	goto b
ai:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	bz = Fn10130(m, b+240, b+224)
	a = m.M
	if bz == 0 {
		c = f
		goto b
	}
	goto l
aj:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cK
	by = Fn10146(m, b+272, b+256)
	a = m.M
	if by != 0 {
		c = f
		goto b
	}
	goto l
u:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	bB = Fn10149(m, b+192, b+176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if 1 < uint32(bB) {
		c = f
		goto b
	}
	goto S
U:
	if aI != 1 {
		goto ak
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if c2 == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
		dv = *(*float64)(unsafe.Add(a, uint32(b)+848))
		dw = *(*float64)(unsafe.Add(a, uint32(l5)))
		*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(dv, dw)
		goto w
	}
ak:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	Fn9558(m, b+3040, b+96, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c8
	goto w
V:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	Fn9166(m, b+3040, b+64, 130592, b+48, 4069752, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aT, b, aU, aV, I, c, i, aW, j, y, aX, J, K, L, aY, aZ int32
	var N, k, a0, l, z, a1, O, P, Q, a2, R, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, n, bc, S, bd, be, T, U, o, bf, bg, bh, bi int32
	var bj, V, bk, W, p, bl, X, bm, bn, bo, bp, bq, br, bs, bt, Y int32
	var q, bu, r, A, bv, Z, aa, ab, bw, bx, ac, s, by, t, B, bz int32
	var ad, ae, af, bA, bB, ag, C, bC, bD, ah, u, bE, v, D, bF, ai int32
	var aj, ak, bG, bH, bI int32
	var d, bJ, bK, bL, bM, al, am, bN, bO, bP, bQ, bR, bS, an, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, g, ao, b1, b2, b3, b4, ap, b5, b6, b7 int64
	var b8, b9, ca, cb, aq, ar, as, cc, cd, w, ce, at, cf, cg, au, ch int64
	var ci, e, cj, ck, cl, cm, cn, av, aw, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, ax, cD, cE, ay, cF, az, aA, aB int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, aC, cO, cP, cQ, cR, cS, aD, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aE, aF, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, aG, aH, aI, aJ, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, aK, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, E, dB, x, dC, dD, dE, aL, aM, F, dF, dG, h float64
	var aN, G, aO, aP, aQ, H, f, dH, dI, dJ, dK, dL, dM, dN, dO, dP float64
	var dQ, dR, aR, aS, dS, dT float64
	_ = bf
	aT = m.G0
	b = aT - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aU-(b+864)) < 131073 {
		goto k
	}
	Fn8678(m, b+864)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto w
	}
	i = I
x:
	if i == 0 {
		j = I
		goto y
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aW
y:
	if j == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[27])))
	if int32(uint32(y)>>16) != j {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + aX
	K = y & 65535
	L = K << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bK
	dy = *(*float64)(unsafe.Add(a, uint32(J+L+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dy
z:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	Fn10157(m, b+816, b+672, 125312, 3050376)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bO
A:
	N = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bP == 7 {
		goto B
	}
	k = N
C:
	if k == 0 {
		l = N
		goto D
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a0
D:
	if l == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+3050448+l<<2&28)))
	if int32(uint32(z)>>16) != l {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + a1
	P = z & 65535
	Q = P << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bQ
	dA = *(*float64)(unsafe.Add(a, uint32(O+Q+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dA
E:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bT
	if base.I32_wrap_i64(an) != 195 {
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bU != 1 {
		goto c
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ge(E, float64(0)) == 0 {
		goto c
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+832))
	R = c + base.I32_trunc_sat_f64_u(dB)
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(E, base.F64_convert_i32_s(a3)) == 0 {
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(E))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a4)
F:
	x = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4631952216750555136
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ao
	if g != ao {
		goto G
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_ge(dC, float64(48)) != 0 {
		goto n
	}
f:
	if base.I32_wrap_i64(g) != 4 {
		goto H
	}
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cg
	au = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	Fn9070(m, b+832, 7, b+480, b+464)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aQ = dF
I:
	H = base.F64_add(aQ, float64(-97))
	if base.F64_lt(H, float64(0)) != 0 {
		goto g
	}
	if base.F64_gt(H, float64(5)) != 0 {
		goto g
	}
	o = 0
	e = 1
	f = base.F64_add(H, float64(10))
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e
	bf = base.B2i32(e != 1)
	if e != 1 {
		goto o
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj != 1 {
		goto o
	}
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(f, dH) == 0 {
		goto p
	}
g:
	if g != 1 {
		goto J
	}
	if base.F64_ne(x, float64(95)) != 0 {
		goto i
	}
j:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cZ
	Y = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c0 == 7 {
		goto K
	}
	q = Y
L:
	if q == 0 {
		r = Y
		goto M
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bu
M:
	if r == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[28])))
	if int32(uint32(A)>>16) != r {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + bv
	aa = A & 65535
	ab = aa << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c1
	dP = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dP
N:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
r:
	m.G0 = b + 2928
	return
a:
	return
w:
	i = base.I32_trunc_sat_f64_u(dx)
	goto x
l:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
	Fn9162(m, b+2912, b+688, 245536, 3050304)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto z
B:
	k = base.I32_trunc_sat_f64_u(dz)
	goto C
m:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	Fn9162(m, b+2912, b+656, 45304, 3050448)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto E
c:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	Fn9869(m, b+2912, b+640, b+624)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b0
	goto F
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4633218854145753088
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ap
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if b5 != ap {
		goto O
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_le(dD, float64(57)) == 0 {
		goto f
	}
P:
	if base.I32_wrap_i64(g) == 4 {
		goto Q
	}
	if g == 1 {
		aL = x
		goto R
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	Fn9067(m, b+2912, b+544)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aL = dE
R:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	aM = base.F64_add(aL, float64(-48))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aM
	o = 0
	e = aq
	f = aM
	goto h
G:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	a6 = Fn10149(m, b+608, b+592)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 1 < uint32(a6) {
		goto f
	}
	goto n
O:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	a8 = Fn10149(m, b+576, b+560)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 < a8 {
		goto f
	}
	goto P
Q:
	ar = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	Fn9070(m, b+2912, 1, b+528, b+512)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ce
	F = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if w&-129 != 67 {
		o = 0
		e = w
		f = F
		goto h
	}
	n = -32
S:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	if bc != base.I32_trunc_sat_f64_u(F) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = 0
T:
	S = n + 4
	if S != 0 {
		n = S
		goto S
	}
	o = 1
	e = w
	f = F
	goto h
H:
	if g == 1 {
		h = x
		goto U
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ci
	Fn9067(m, b+2912, b+496)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	h = dG
U:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
W:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	aP = base.F64_convert_i32_s(U | 32)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aP
	aQ = aP
	goto I
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		T = 0
		goto X
	}
	aN = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aN)), h)
	if base.F64_lt(G, float64(0)) != 0 {
		goto Y
	}
	aO = G
Z:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
X:
	U = T
	goto W
Y:
	aO = base.F64_add(G, aN)
	goto Z
p:
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(av) == 4 {
		goto aa
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw&4294967295 != 4 {
		goto ab
	}
aa:
	co = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	Fn9070(m, b+2912, 2, b+384, b+368)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ct
ac:
	if o == 0 {
		goto ad
	}
	p = -32
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	if bl != base.I32_trunc_sat_f64_u(f) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30]))) = 0
af:
	X = p + 4
	if X != 0 {
		p = X
		goto ae
	}
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	if e != 1 {
		goto s
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cy != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	dK = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(f, dK)
ag:
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	if ax == 1 {
		az = ax
		goto ah
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cE
	Fn9067(m, b+2912, b+320)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cF
	az = ay & 4294967295
ah:
	if base.I32_wrap_i64(az) != 4 {
		goto ai
	}
	aA = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	Fn9085(m, b+720, b+304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	Fn9070(m, b+2912, 0, b+288, b+272)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cL
aj:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	goto A
o:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	bg = Fn10149(m, b+448, b+432)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if uint32(bg) < 2 {
		goto g
	}
	goto p
ab:
	if av == 1 {
		V = b + 800
		goto ak
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	Fn9067(m, b+2912, b+416)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	V = b + 2912
ak:
	dI = *(*float64)(unsafe.Add(a, uint32(V)))
	if aw == 1 {
		W = l2
		goto al
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	Fn9067(m, b+736, b+400)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	W = b + 736
al:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	dJ = *(*float64)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_mul(dI, dJ)
	goto ac
s:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cC
	Fn9558(m, b+800, b+352, b+336)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ag
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	dL = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(dL, float64(1))
	goto aj
d:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c9
	ac = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if da == 7 {
		goto am
	}
	s = ac
an:
	if s == 0 {
		t = ac
		goto ao
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = by
ao:
	if t == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[31])))
	if int32(uint32(B)>>16) != t {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ad = c + bz
	ae = B & 65535
	af = ae << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = db
	dR = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dR
ap:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	Fn10157(m, b+784, b+176, 125312, 3050664)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if aJ != 1 {
		goto aq
	}
	if aI != 1 {
		goto b
	}
	if base.F64_eq(aR, aS) != 0 {
		goto e
	}
b:
	ah = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l1)))
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dm == 7 {
		goto ar
	}
	u = ah
as:
	if u == 0 {
		v = ah
		goto at
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bE
at:
	if v == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[32])))
	if int32(uint32(D)>>16) != v {
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ai = c + bF
	aj = D & 65535
	ak = aj << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dn
	dT = *(*float64)(unsafe.Add(a, uint32(ai+ak+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = dT
au:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dq
	if base.I32_wrap_i64(aK) == 0 {
		goto av
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	Fn9166(m, b+2912, b+80, 125312, b+64, 3050808, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dw
	goto r
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4631952216750555136
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aC
	cO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if cO != aC {
		goto aw
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_ge(dM, float64(48)) != 0 {
		goto v
	}
	goto d
J:
	if base.I32_wrap_i64(g) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(x) == 95 {
		goto j
	}
	goto i
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4633218854145753088
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aD
	cT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if cT != aD {
		goto ax
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_le(dN, float64(57)) == 0 {
		goto d
	}
	goto j
aw:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cS
	bq = Fn10149(m, b+256, b+240)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if 1 < uint32(bq) {
		goto d
	}
	goto v
ax:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cX
	bs = Fn10149(m, b+224, b+208)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 0 < bs {
		goto d
	}
	goto j
K:
	q = base.I32_trunc_sat_f64_u(dO)
	goto L
q:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	Fn9162(m, b+2912, b+48, 125784, 3050520)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto N
am:
	s = base.I32_trunc_sat_f64_u(dQ)
	goto an
t:
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	Fn9162(m, b+2912, b+192, 245536, 3050592)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ap
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto r
aq:
	ag = base.I32_wrap_i64(aI)
	C = base.I32_wrap_i64(aJ)
	if C&-129 != 67 {
		goto ay
	}
	if ag&-129 == 67 {
		goto az
	}
ay:
	if C != ag {
		goto b
	}
	if C != 4 {
		goto aA
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	bC = Fn10146(m, b+160, b+144)
	a = m.M
	if bC == 0 {
		goto e
	}
	goto b
aA:
	if base.I32_trunc_sat_f64_u(aR) == base.I32_trunc_sat_f64_u(aS) {
		goto e
	}
	goto b
az:
	di = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	bD = Fn10130(m, b+128, b+112)
	a = m.M
	if bD == 0 {
		goto b
	}
	goto e
ar:
	u = base.I32_trunc_sat_f64_u(dS)
	goto as
u:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	Fn9162(m, b+2912, b+96, 245536, 3050736)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto au
av:
	Fn10017(m, 42, 96824)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3519(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, aI, aJ, d, g, aK, aL, aM, aN, aO, C, D, E, j, aP int32
	var aQ, F, aR, aS, aT, G, H, aU, aV, aW, k, aX, I, aY, aZ, a0 int32
	var J, K, a1, a2, a3, l, a4, L, a5, a6, N, h, O, a7, a8, a9 int32
	var ba, bb, n, o, P, bc, Q, f, bd, R, be, bf, bg, bh, bi, bj int32
	var p, bk, S, bl, bm, q, bn, T, bo, bp, U, i, bq, V, br, bs int32
	var bt int32
	var c, W, bu, r, X, bv, s, Y, bw, bx, by, t, Z, aa, ab, ac int64
	var bz, bA, ad, bB, bC, bD, u, ae, af, bE, bF, bG, bH, bI, bJ, ag int64
	var bK, bL, v, ah, ai, aj, ak, bM, al, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, am, bX, bY, bZ, e, an, b0, b1, b2, b3, ao, b4, b5 int64
	var b6, b7, b8, ap, b9, ca, cb, cc, cd, w, ce, cf, cg, ch, aq, ci int64
	var cj, ck, cl, ar, cm, cn, co, x, as, at, cp, cq, cr, cs, ct, cu int64
	var cv, cw, A, B, y, au, av, cx, cy, cz, aw, cA, cB, cC, cD, cE int64
	var cF, ax, cG, cH, cI, cJ, ay, cK, cL, cM, z, az, aA, cN, cO, cP int64
	var cQ, aB int64
	var cR, cS, cT, cU, aC, aD, cV, cW, cX, aE, cY, aF, cZ, c0, c1, c2 float64
	var c3, c4, aG, c5, c6 float64
	aH = m.G0
	b = aH - 3792
	m.G0 = b
	if 33030144 <= uint32(b+1744) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aI-(b+1744)) < 131073 {
		goto b
	}
	Fn8678(m, b+1744)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = d + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+384)))
	cR = *(*float64)(unsafe.Add(a, uint32(g)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	Fn9881(m, b+1728, b+944, b+928)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(g)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = cS
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = r
	X = int64(*(*uint8)(unsafe.Add(a, uint32(g)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bv
	Fn9881(m, b+1680, b+912, b+896)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	cT = *(*float64)(unsafe.Add(a, uint32(g)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = cT
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(g)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = s
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bw
	Fn9881(m, b+1664, b+880, b+864)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = by
	Fn10157(m, b+1712, b+848, 129824, 2747184)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = t
	Z = 4684983311825633280
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	Fn9870(m, b+1648, b+832, b+816, b+800)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bA
	C = 0
	D = 2
	E = Fn10106(m, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+E))) = C
	Fn9120(m, b+1632, D)
	a = m.M
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	j = d + base.I32_trunc_sat_f64_u(cU)
	aP = 72
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = base.F64_convert_i32_u(E)
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aQ)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if F != 0 {
		goto c
	}
	aR = Fn10115(m, 167176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(aR)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bD
	Fn9394(m, b+1328, b+784, 2149944, b+768)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = u
	ae = 4682000336779476992
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
	Fn9876(m, b+1328, b+752, b+736, b+720, b+704)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bJ
	G = 0
	H = Fn10106(m, G, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+H))) = G
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ag
	aC = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = aC
	aU = Fn10115(m, 167200)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ag
	aD = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = aD
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	Fn10157(m, b+1616, b+688, 129072, 2747256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = v
	ah = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	Fn9870(m, b+1584, b+672, b+656, b+640)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9120(m, b+1568, 2)
	a = m.M
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	k = d + base.I32_trunc_sat_f64_u(cV)
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = cW
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bM)
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aX)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if I != 0 {
		goto e
	}
	aY = Fn10115(m, 167232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aY)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	Fn9394(m, b+1328, b+624, 2150016, b+608)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	Fn10157(m, b+1328, b+592, 129096, 2747328)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bU
	cX = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cX
	J = 0
	K = Fn10106(m, J, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+K))) = J
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	Fn10157(m, b+1520, b+576, 166864, 2747400)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aE = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aE
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	Fn9212(m, b+1328, b+560, b+544)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = aE
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	Fn9894(m, b+1328, b+528, b+512, b+496, b+480)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	Fn9120(m, b+1504, 2)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	l = d + base.I32_trunc_sat_f64_u(aF)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(b3)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cY
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(a4)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if L != 0 {
		goto g
	}
	a5 = Fn10115(m, 167256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(a5)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	Fn9394(m, b+1328, b+464, 2150088, b+448)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	N = 2
	Fn9120(m, b+1488, N)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	h = d + base.I32_trunc_sat_f64_u(cZ)
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = c0
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(b7)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aF
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if O != 0 {
		goto i
	}
	a7 = Fn10115(m, 167280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(a7)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	Fn9394(m, b+1328, b+432, 2150160, b+416)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
j:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	Fn10157(m, b+1472, b+400, 130272, 2747472)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cf
	Fn9881(m, b+1456, b+384, b+368)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	n = Fn10049(m, bb, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	Fn10109(m, n, P, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(n)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ck
	Fn9309(m, b+1328, b+336, b+320)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	Q = 3
	Fn9120(m, b+1440, Q)
	a = m.M
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	f = d + base.I32_trunc_sat_f64_u(c2)
	bd = 18504
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bd)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(cl)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aC
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = c1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if R != 0 {
		goto k
	}
	be = Fn10115(m, 167312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(be)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	Fn9394(m, b+1328, b+304, 2150232, b+288)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
l:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = x
	as = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = at
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cs
	Fn9876(m, b+1328, b+272, b+256, b+240, b+224)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cu
	bh = Fn10115(m, 167352)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cw
	Fn10157(m, b+1328, b+208, 129440, 2747544)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = B
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = y
	au = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn9870(m, b+1600, b+192, b+176, b+160)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn9120(m, b+1328, 2)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cy
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	p = d + base.I32_trunc_sat_f64_u(c3)
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = c4
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cz)
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bk)
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if S != 0 {
		goto m
	}
	bl = Fn10115(m, 167376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bl)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cC
	Fn9394(m, b+1328, b+144, 2150304, b+128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
n:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cE
	Fn9120(m, b+1552, 2)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	q = d + base.I32_trunc_sat_f64_u(aG)
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = c5
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(cF)
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bn)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if T != 0 {
		goto o
	}
	bo = Fn10115(m, 167400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bo)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	Fn9394(m, b+1328, b+112, 2150376, b+96)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	U = 2
	Fn9120(m, b+1536, U)
	a = m.M
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	i = d + base.I32_trunc_sat_f64_u(c6)
	bq = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cJ)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aG
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(bh)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if V != 0 {
		goto q
	}
	br = Fn10115(m, 167424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(br)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn9394(m, b+1328, b+80, 2150448, b+64)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
r:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = z
	az = 4682000886535290880
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b))) = cQ
	Fn9876(m, b+1328, b+48, b+32, b+16, b)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		aB = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
		*(*int64)(unsafe.Add(a, uint32(l0))) = aB
		m.G0 = b + 3792
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(F)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(L)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(R)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(S)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(T)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(V)
	goto r
}
func Fn4982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, I, bu, bv, af int64
	var J, bw, bx, by, bz, ag, K, q, h, bA, bB, bC, bD, i, ah, ai int64
	var bE, bF, aj, ak, bG, al, bH, bI, L, am, an, bJ, bK, ao, ap, N int64
	var aq, B, j, bL, O, ar, bM, bN, as, at, au, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, av, aw, bW, bX, bY, ax, ay, bZ, b0, az, aA, b1, b2 int64
	var b3, P, k, aB, Q, b4, aC, b5, b6, aD, C, D, R, b7, b8, E int64
	var b9, ca, cb, cc, cd, aE, aF, ce, cf, cg, g, ch, ci, cj, ck, r int64
	var l, aG, aH, cl, cm, aI, aJ, cn, co, cp, cq, cr, cs, ct, cu, s int64
	var aK, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, aL int64
	var cI, b, aM, cJ, cK, cL, aN, cM, cN, cO, cP, cQ, F, cR, cS, cT int32
	var aO, aP, cU, e, aQ, G, S, T, U, d, cV, cW, aR, cX, cY, aS int32
	var cZ, V, c0, c1, c2, aT, c3, c4, t, u, c5, aU, W, n, c6, c7 int32
	var c8, aV, c9, aW, da, db, dc, dd, de, df, dg, dh, di, aX, dj, X int32
	var dk, dl, dm, dn, aY, aZ, do, a0, a1, a2, dp, Y, dq, dr, Z, o int32
	var ds, aa, dt, du, dv, a3, dw, v, a4, ab, dx, dy, w, a5, dz, x int32
	var dA, a6, dB, a7, a8, dC, dD int32
	var dE, dF, a9, ba, bb, ac, y, dG, bc, bd, dH, dI, dJ, be, dK, dL float64
	var dM, dN, dO, ad, dP, H, ae, bf, dQ, f, z, dR, bg, bh, bi, A float64
	var bj, dS float64
	_ = cS
	c = 0
	cI = m.G0
	b = cI - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aM != 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= cK {
		goto D
	}
	I = -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
q:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bv
	cT = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = aO + cJ
	af = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	a9 = *(*float64)(unsafe.Add(a, uint32(aP)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a9
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	if af == 72 {
		goto F
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	Fn9115(m, b+768, b+496)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	Fn10116(m, b+480)
	a = m.M
F:
	ba = float64(0)
	ag = 0
	bb = ba
	K = J
	ac = ba
	e = aO
	aQ = cT
	G = base.I32_trunc_sat_f64_u(a9)
	S = 0
G:
	T = l1 + 64
	U = e + G
	q = ag
	y = bb
	d = aQ
c:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cV == 1 {
		aF = q
		bf = y
		aY = d
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if cW != 72 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if aR <= d {
		goto e
	}
	if uint32(aR) <= uint32(d) {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cX) <= uint32(d) {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+cY+d<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
g:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	if base.I32_wrap_i64(ak) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(G)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	bH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	Fn9424(m, b+736, b+432, d)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
J:
	t = d + 1
h:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bI
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	am = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	u = base.I32_wrap_i64(am)
	if uint32(u+-80) < 12 {
		as = L
		goto s
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+752))
	an = 0
	if u == 72 {
		B = an
		goto t
	}
	if u == 195 {
		B = an
		goto t
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	Fn9115(m, b+832, b+416)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	Fn10116(m, b+400)
	a = m.M
	dI = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aU = base.I32_trunc_sat_f64_u(dI)
	N = *(*int64)(unsafe.Add(a, uint32(b)+744))
	aq = N & 4294967295
	if aq != 0 {
		goto u
	}
	if aU != 0 {
		goto u
	}
	B = N
t:
	if u != 72 {
		as = B
		goto s
	}
	W = base.I32_trunc_sat_f64_u(dH)
	n = e + W
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c6 == 0 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c7 == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+c8)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto K
	}
	P = 1
	ad = base.F64_reinterpret_i64(j)
v:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(dg) < 2 {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(dh) <= 1 {
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+di)+8))
	if k == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k
j:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b4
	if base.I32_wrap_i64(Q) != 0 {
		aD = Q
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(W)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	Fn9424(m, b+720, b+368, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	aD = b6
M:
	dP = *(*float64)(unsafe.Add(a, uint32(b)+720))
	X = 0
	C = P
	H = ad
	ae = dP
	D = aD
	R = B
w:
	if R != 0 {
		goto N
	}
	if X == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b8
	Fn9116(m, b+832, b+192)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
O:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cb
	Fn9870(m, b+544, b+176, b+160, b+144)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cd
	Fn9115(m, b+704, b+128)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aE
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dn != 1 {
		Z = 0
		g = C
		f = H
		o = t
		goto P
	}
	aF = C
	bf = H
	aY = t
r:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aZ
	do = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if do == aZ {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if ce == 38 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 1
S:
	Y = T
T:
	cf = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cg
	dq = *(*int32)(unsafe.Add(a, _consts[41]))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dr == 1 {
		goto r
	}
	Z = dq
	g = aF
	f = bf
	o = aY
P:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	Fn9150(m, b+832, b+112, b+96, Z)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+840))
	z = *(*float64)(unsafe.Add(a, uint32(b)+832))
	dR = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aa = e + base.I32_trunc_sat_f64_u(dR)
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dt) < 3 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(du) <= 2 {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+dv)+16))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = l
l:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(aH+-1) {
		goto V
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = r
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = z
	cy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = cD
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = g
	*(*float64)(unsafe.Add(a, uint32(l1)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = K
	*(*float64)(unsafe.Add(a, uint32(l1)+216)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = S
	cE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = cF
	x = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if x == 0 {
		goto m
	}
	dA = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a6 == dA {
		goto m
	}
	if uint32(x) < uint32(a6) {
		goto W
	}
	dB = *(*int32)(unsafe.Add(a, _consts[43]))
	a7 = int32(uint32(x) >> 5)
	a8 = dB + a7&134217472 + a7&224
	cG = *(*int64)(unsafe.Add(a, uint32(a8)))
	cH = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	if cG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(cH^-1) == 0 {
		goto m
	}
W:
	dC = *(*int32)(unsafe.Add(a, _consts[44]))
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(dC+int32(uint32(x)>>9)))) = uint8(dD)
m:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
z:
	m.G0 = b + 848
	return
C:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = br
	if aM != 1 {
		goto X
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	dE = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	dF = *(*float64)(unsafe.Add(a, uint32(l1)+216))
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	ag = bs
	bb = dE
	K = bt
	ac = dF
	e = cM
	aQ = cN
	G = cO
	S = cP
	goto G
D:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	p = *(*int64)(unsafe.Add(a, uint32(l1+cL)+168))
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
		goto q
	}
	if p&4398046511104 == 0 {
		I = p
		goto E
	}
	aN = b + 832
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	goto q
X:
	cQ = m.G0
	F = cQ - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(F))) = 33554836
	cR = *(*int32)(unsafe.Add(a, _consts[45]))
	cS = Fn9991(m, cR, 33554854, F)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if cv != 0 {
		goto Y
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(dS) == 0 {
		goto Z
	}
Y:
	Fn10117(m)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	Fn9116(m, b+832, b)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
Z:
	if a5 == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*float64)(unsafe.Add(a, uint32(l0))) = bj
	goto z
b:
	a5 = base.B2i32(w == 2)
	aK = s
	bj = A
	goto A
ab:
	s = 2
	A = float64(0)
	w = v
	goto b
f:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aj
	goto g
e:
	s = K
	A = ac
	w = S
	goto b
H:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	Fn9207(m, b+832, b+464)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bD
	dG = *(*float64)(unsafe.Add(a, uint32(b)+768))
	V = e + base.I32_trunc_sat_f64_u(dG)
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(c0) < 3 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(c1) <= 2 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+c2)+16))
	if i == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(i) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
o:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ai+-1) {
		goto ad
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+656))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		goto e
	}
	t = d
	goto h
I:
	if h&4398046511104 != 0 {
		aS = b + 832
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
n:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ah
	goto o
ac:
	if i&4398046511104 != 0 {
		aT = b + 656
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto o
ad:
	if ai == 0 {
		t = d
		goto h
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	c3 = Fn10003(m, b+448)
	a = m.M
	if c3 == 0 {
		t = d
		goto h
	}
	goto e
B:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if aW != 67 {
		goto ae
	}
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	Fn9060(m, b+832, b+224, b+208)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
af:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	X = 0
	C = bY
	H = dN
	ae = dO
	D = b3
	R = as
	goto w
ag:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	Fn9060(m, b+832, b+288, b+272)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto B
u:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	Fn9207(m, b+832, b+352)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn9207(m, b+832, b+336)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+832))
	X = base.B2i32(aq == 0) | base.B2i32(aU != 0)
	C = bU
	H = dL
	ae = dM
	D = bV
	R = N
	goto w
s:
	aW = u & -129
	if aW == 67 {
		goto ag
	}
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = au
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn9878(m, b+832, b+320, b+304)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto B
d:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(W)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	Fn9424(m, b+832, b+384, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+832))
	P = bN
	ad = dK
	goto v
K:
	if j&4398046511104 == 0 {
		goto ah
	}
	aV = b + 832
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	O = bL
	be = dJ
ai:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		ad = be
		goto v
	}
	goto d
ah:
	O = int64(uint64(j)>>43) & 255
	be = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ai
ae:
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	Fn9878(m, b+832, b+256, b+240)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto af
i:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	goto j
L:
	if k&4398046511104 != 0 {
		aX = b + 832
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
Q:
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = dp
	goto S
R:
	dQ = *(*float64)(unsafe.Add(a, uint32(T)))
	a0 = base.I32_trunc_sat_f64_u(dQ)
	if a0 != 0 {
		goto aj
	}
	a1 = 2
ak:
	*(*int32)(unsafe.Add(a, _consts[41])) = a1
	if a0 != 0 {
		goto al
	}
	a2 = l1 + 48
am:
	Y = a2
	goto T
aj:
	a1 = 1
	goto ak
al:
	a2 = T
	goto am
k:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	goto l
U:
	if l&4398046511104 != 0 {
		a3 = b + 512
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
x:
	v = 2
	if Z != v {
		goto an
	}
	s = r
	A = z
	w = v
	goto b
V:
	if aH == 0 {
		goto y
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	dw = Fn10003(m, b+80)
	a = m.M
	if dw == 0 {
		goto y
	}
	goto x
an:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g
	if g != 1 {
		goto ao
	}
	aI = 1
	bi = float64(0)
	aJ = 2
	if r != aI {
		s = aJ
		A = bi
		w = v
		goto b
	}
	if base.F64_eq(f, z) != 0 {
		q = aI
		y = f
		d = o
		goto c
	}
	s = aJ
	A = bi
	w = v
	goto b
ao:
	a4 = base.I32_wrap_i64(r)
	ab = base.I32_wrap_i64(g)
	if ab&-129 != 67 {
		goto ap
	}
	if a4&-129 == 67 {
		goto aq
	}
ap:
	if ab == a4 {
		goto ar
	}
	a5 = 1
	aK = 2
	bj = float64(0)
	goto A
p:
	goto ab
aq:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	dy = Fn10130(m, b+32, b+16)
	a = m.M
	if dy != 0 {
		q = g
		y = f
		d = o
		goto c
	}
	goto p
ar:
	if ab != 4 {
		goto as
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	dx = Fn10146(m, b+64, b+48)
	a = m.M
	if dx == 0 {
		q = g
		y = f
		d = o
		goto c
	}
	goto p
as:
	if base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(z) {
		q = g
		y = f
		d = o
		goto c
	}
	goto p
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto z
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, J, c, h, aW, i, y, aX, K, L, N, aY, aZ int32
	var O, j, a0, k, z, a1, P, Q, R, a2, a3, a4, a5, a6, a7, a8 int32
	var S, l, a9, n, A, ba, T, U, V, bb, bc, bd, W, o, be, p int32
	var B, bf, X, Y, Z, bg, bh, bi, bj, bk, bl, bm, bn, aa, ab, q int32
	var bo, r, C, bp, ac, ad, ae, bq, br, bs, bt, bu, bv, s, t, af int32
	var bw, bx, by, bz, bA, ag, u, bB, v, D, bC, ah, ai, aj, bD, bE int32
	var d, bF, bG, bH, bI, bJ, bK, E, F, ak, al, bL, bM, bN, bO, bP int64
	var bQ, am, an, bR, bS, ao, bT, bU, G, ap, aq, bV, bW, ar, as, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, at, au, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, av, aw, ax, ay, az, ch, H, aA, aB, aC, ci int64
	var I, w, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aD, aE, ct, cu int64
	var aF, cv, cw, aG, aH, cx, cy, cz, cA, cB, cC, cD, cE, aI, aJ, cF int64
	var cG, cH, cI, cJ, cK, x, cL, cM, cN, cO, cP, aK, aL, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aM, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, aN, aO, dj, dk, dl int64
	var dm int64
	var dn, do, dp, dq, aP, aQ, e, dr, ds, f, dt, du, aR, aS, dv, dw float64
	var dx, dy, dz, g float64
	aT = m.G0
	b = aT - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aU-(b+1152)) < 131073 {
		goto e
	}
	Fn8678(m, b+1152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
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
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bG
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bH == 7 {
		goto t
	}
	h = J
u:
	if h == 0 {
		i = J
		goto v
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aW
v:
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[46])))
	if int32(uint32(y)>>16) != i {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	K = c + aX
	L = y & 65535
	N = L << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bI
	do = *(*float64)(unsafe.Add(a, uint32(K+N+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = do
w:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ak
	al = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	Fn9870(m, b+1136, b+768, b+752, b+736)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	O = 0
	dp = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 7 {
		goto x
	}
	j = O
y:
	if j == 0 {
		k = O
		goto z
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a0
z:
	if k == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[47])))
	if int32(uint32(z)>>16) != k {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	P = c + a1
	Q = z & 65535
	R = Q << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bO
	dq = *(*float64)(unsafe.Add(a, uint32(P+R+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dq
A:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	Fn9881(m, b+976, b+704, b+688)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(ao+-1) {
		goto B
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto h
	}
i:
	W = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l1)))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cp == 7 {
		goto C
	}
	o = W
D:
	if o == 0 {
		p = W
		goto E
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = be
E:
	if p == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[48])))
	if int32(uint32(B)>>16) != p {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	X = c + bf
	Y = B & 65535
	Z = Y << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cq
	du = *(*float64)(unsafe.Add(a, uint32(X+Z+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = du
F:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	Fn9881(m, b+848, b+448, b+432)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aF+-1) {
		goto G
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto k
	}
l:
	ag = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l1)))
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if df == 7 {
		goto H
	}
	u = ag
I:
	if u == 0 {
		v = ag
		goto J
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bB
J:
	if v == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[49])))
	if int32(uint32(D)>>16) != v {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ah = c + bC
	ai = D & 65535
	aj = ai << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dg
	dz = *(*float64)(unsafe.Add(a, uint32(ah+aj+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dz
n:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dj
	Fn9870(m, b+1008, b+32, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	g = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 3200
	return
a:
	return
t:
	h = base.I32_trunc_sat_f64_u(dn)
	goto u
f:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bK
	Fn9162(m, b+1008, b+784, 269720, 3431400)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto w
x:
	j = base.I32_trunc_sat_f64_u(dp)
	goto y
g:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bQ
	Fn9162(m, b+1008, b+720, 99176, 3431472)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto A
h:
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(G) == 0 {
		goto K
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	aq = 4684045978162954240
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aq
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	Fn9166(m, b+1104, b+656, 139696, b+640, 3431544, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = as
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = as
	Fn9166(m, b+1008, b+624, 130528, b+608, 3431616, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	Fn9166(m, b+1008, b+592, 130592, b+576, 3431688, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b6
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = at
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = au
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = au
	Fn9166(m, b+1008, b+560, 124360, b+544, 3431760, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ca
	S = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 7 {
		goto L
	}
	l = S
M:
	if l == 0 {
		n = S
		goto N
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a9
N:
	if n == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[50])))
	if int32(uint32(A)>>16) != n {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	T = c + ba
	U = A & 65535
	V = U << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cc
	ds = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ds
O:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cg
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = av
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ax = aw + -1
	if 3 < uint64(ax) {
		goto c
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto P
	}
	ay = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ay) {
		goto Q
	}
	az = ay
R:
	H = az
p:
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	aA = G + -1
	if 3 < uint64(aA) {
		goto d
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto S
	}
	aB = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aB) {
		goto T
	}
	aC = aB
U:
	I = aC
q:
	w = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	Fn9895(m, b+1008, b+512, b+496, b+480, 6, b+864)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = float64(1)
	goto b
B:
	if ao == 0 {
		goto i
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	a4 = Fn10003(m, b+672)
	a = m.M
	if a4 == 0 {
		goto i
	}
	goto h
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	l = base.I32_trunc_sat_f64_u(dr)
	goto M
o:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	Fn9162(m, b+1008, b+528, 280440, 3431832)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto O
c:
	H = aw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto p
P:
	if base.F64_ge(f, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
V:
	ch = Fn9997(m, f)
	a = m.M
	H = ch
	goto p
Q:
	az = 9221120237041090560
	goto R
d:
	I = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto q
S:
	if base.F64_ge(e, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
W:
	ci = Fn9997(m, e)
	a = m.M
	I = ci
	goto q
T:
	aC = 9221120237041090560
	goto U
C:
	o = base.I32_trunc_sat_f64_u(dt)
	goto D
j:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cs
	Fn9162(m, b+1008, b+464, 99280, 3431904)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto F
k:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj == 0 {
		goto X
	}
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aG
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aH
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	Fn9166(m, b+1088, b+400, 130528, b+384, 3431976, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cC
	Fn9166(m, b+1008, b+368, 130592, b+352, 3432048, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cE
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	Fn9166(m, b+1008, b+336, 124360, b+320, 3432120, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cK
	Fn10157(m, b+1008, b+304, 127048, 3432192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cL
	if x == 0 {
		goto r
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aa = base.I32_trunc_sat_f64_u(dv)
	if x != 7 {
		goto Y
	}
	if aa == 0 {
		goto r
	}
Y:
	ab = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cM == 7 {
		goto Z
	}
	q = ab
aa:
	if q == 0 {
		r = ab
		goto ab
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bo
ab:
	if r == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[51])))
	if int32(uint32(C)>>16) != r {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ac = c + bp
	ad = C & 65535
	ae = ad << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cN
	dx = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dx
ac:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cT
	Fn9870(m, b+1056, b+272, b+256, b+240)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if base.I32_wrap_i64(x) != 72 {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	if bs == 0 {
		goto ae
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cV
	Fn10157(m, b+1040, b+160, 111680, 3432336)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	Fn9870(m, b+1008, b+144, b+128, b+112)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = float64(1)
	goto b
G:
	if aF == 0 {
		goto l
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	bi = Fn10003(m, b+416)
	a = m.M
	if bi == 0 {
		goto l
	}
	goto k
r:
	Fn10017(m, 42, 97192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	q = base.I32_trunc_sat_f64_u(dw)
	goto aa
s:
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	Fn9162(m, b+1008, b+288, 245072, 3432264)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ac
ad:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c8
	Fn10157(m, b+1024, b+224, 111680, 6205704)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = de
	Fn9870(m, b+1008, b+208, b+192, b+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = float64(1)
	goto b
ae:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	s = Fn10049(m, bv, 72)
	a = m.M
	t = c + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	Fn10109(m, s, af, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(s)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	Fn9301(m, b+1008, b+80, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	g = float64(1)
	goto b
H:
	u = base.I32_trunc_sat_f64_u(dy)
	goto I
m:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	Fn9162(m, b+1008, b+48, 262600, 3432408)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, s, c, d, X, e, n, Y, t, u, v, Z, aa int32
	var w, f, ab, g, o, ac, x, y, z, ad, ae, A, h, af, i, p int32
	var ag, B, C, D, ah, ai, aj, ak, al, E, j, am, k, q, an, F int32
	var G, H, ao, ap, aq int32
	var l, ar, as, at, au, av, aw, I, J, K, L, ax, ay, az, aA, aB int64
	var aC, N, O, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW, r, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, P, Q, a6, a7, a8, a9, ba, bb, R int64
	var bc, bd, be, bf, bg, bh, S, T, bi, bj float64
	U = m.G0
	b = U - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at == 7 {
		goto i
	}
	d = s
j:
	if d == 0 {
		e = s
		goto k
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = X
k:
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[52])))
	if int32(uint32(n)>>16) != e {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	t = c + Y
	u = n & 65535
	v = u << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	bd = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bd
l:
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	K = 4683252130767699968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn9870(m, b+304, b+256, b+240, b+224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = 0
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if az == 7 {
		goto m
	}
	f = w
n:
	if f == 0 {
		g = w
		goto o
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ab
o:
	if g == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[53])))
	if int32(uint32(o)>>16) != g {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + ac
	y = o & 65535
	z = y << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	bf = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bf
p:
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn9881(m, b+304, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aG
	A = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto q
	}
	h = A
r:
	if h == 0 {
		i = A
		goto s
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = af
s:
	if i == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[54])))
	if int32(uint32(p)>>16) != i {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + ag
	C = p & 65535
	D = C << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	bh = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bh
t:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	Fn10157(m, b+336, b+144, 171752, 3882336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9870(m, b+304, b+128, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn10157(m, b+368, b+80, 127936, 3882408)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	aX = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	if 1 < uint64(r+-1) {
		goto u
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+368))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto g
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 0 {
		goto v
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
w:
	m.G0 = b + 2432
	return
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(bc)
	goto j
d:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	Fn9162(m, b+304, b+272, 444072, 3882120)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(be)
	goto n
e:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	Fn9162(m, b+304, b+208, 444040, 3882192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
q:
	h = base.I32_trunc_sat_f64_u(bg)
	goto r
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9162(m, b+304, b+160, 443768, 3882264)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto t
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	E = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 7 {
		goto x
	}
	j = E
y:
	if j == 0 {
		k = E
		goto z
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = am
z:
	if k == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[55])))
	if int32(uint32(q)>>16) != k {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + an
	G = q & 65535
	H = G << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	bj = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bj
A:
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	Fn9870(m, b+304, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
u:
	if r == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	al = Fn10003(m, b+64)
	a = m.M
	if al == 0 {
		goto b
	}
	goto g
x:
	j = base.I32_trunc_sat_f64_u(bi)
	goto y
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	Fn9162(m, b+304, b+48, 443768, 3882480)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto A
v:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto w
}
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, aT, h, aU, e, aV, aW, aX, l, aY int32
	var aZ, a0, a1, n, a2, a3, a4, a5, a6, a7, o, a8, a9, ba, p, bb int32
	var bc, bd, q, be, bf, bg, bh, r, bi, bj, bk, bl, bm, g, bn, c int32
	var bo, bp, bq, s, t, br, bs, bt, bu, u, bv, bw, bx, v, by, bz int32
	var bA, w, bB, bC, bD, x, y, bE, bF, bG, bH, z, A, bI, bJ, bK int32
	var bL, bM, B, bN, bO, bP, bQ, bR, bS, bT int32
	var f, C, bU, bV, bW, bX, bY, bZ, b0, b1, D, b2, b3, E, F, b4 int64
	var b5, G, H, b6, b7, I, J, b8, b9, K, L, ca, cb, N, O, cc int64
	var cd, P, Q, ce, cf, R, S, cg, ch, T, U, ci, cj, V, W, ck int64
	var cl, X, Y, cm, cn, Z, co, cp, aa, ab, cq, cr, ac, ad, ae, cs int64
	var ct, af, ag, cu, cv, ah, ai, cw, cx, aj, ak, cy, cz, al, am, cA int64
	var cB, an, ao, cC, cD, ap, aq, cE, cF, ar, as, cG, cH, at, au, cI int64
	var cJ, av, aw, cK, cL, ax, ay, cM, cN, az, aA, cO, cP, aB, cQ, cR int64
	var aC, aD, cS, cT, cU, cV, cW, cX, cY, aE, aF, aG, i, aH, aI, aJ int64
	var cZ, c0, c1, c2 int64
	var k, c3, c4, aK, j, aL, c5, aM, d float64
	aN = m.G0
	b = aN - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aO-(b+1504)) < 131073 {
		goto e
	}
	Fn8678(m, b+1504)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f
	k = float64(1)
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == f {
		d = k
		goto b
	}
	if C != 7 {
		goto g
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(c3) == 0 {
		d = k
		goto b
	}
g:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bV
	Fn10157(m, b+1488, b+976, 97528, 5396136)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bX
	aR = Fn10129(m, b+960, 110224, 16)
	a = m.M
	if aR == 0 {
		goto h
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bZ
	Fn10157(m, b+1472, b+944, 127912, 5396208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b1
	Fn10157(m, b+1456, b+928, 97528, 5396280)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if h|128 != 195 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	e = aU + base.I32_trunc_sat_f64_u(c4)
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aV + -11 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	d = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 3616
	return
d:
	return
c:
	d = float64(0)
	goto b
h:
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cp
	Fn10157(m, b+3600, b+560, 97528, 5396352)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	bk = Fn10129(m, b+544, 103672, 14)
	a = m.M
	if bk == 0 {
		goto o
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cr
	Fn10157(m, b+3600, b+528, 127912, 5396424)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	Fn10157(m, b+1440, b+512, 97528, 5396496)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if g|128 != 195 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	c = bn + base.I32_trunc_sat_f64_u(c5)
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bo + -18 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
		goto a
	case 9:
		goto u
	case 10:
		goto v
	}
j:
	if h != 195 {
		goto w
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	r = bg
x:
	if r != 84 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Y
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cn
	Z = 4682160315721318400
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Y
	bi = Fn10130(m, b+912, b+896)
	a = m.M
	if bi != 0 {
		goto c
	}
	goto a
k:
	if h != 195 {
		goto y
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	q = bc
z:
	if q != 84 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cj
	V = 4682213092279451648
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	aL = float64(0)
	be = Fn10130(m, b+880, b+864)
	a = m.M
	if be != 0 {
		d = aL
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cl
	X = 4682155367918993408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = W
	bf = Fn10130(m, b+848, b+832)
	a = m.M
	if bf == 0 {
		goto a
	}
	d = aL
	goto b
n:
	if h != 195 {
		goto A
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = a9
B:
	if p != 84 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = S
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	T = 4682183405465501696
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	bb = Fn10130(m, b+816, b+800)
	a = m.M
	if bb != 0 {
		goto c
	}
	goto a
m:
	if h != 195 {
		goto C
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = a6
D:
	if o != 84 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Q
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cf
	R = 4682140524512018432
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	a8 = Fn10130(m, b+784, b+768)
	a = m.M
	if a8 == 0 {
		goto a
	}
	goto c
l:
	if h != 195 {
		goto E
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	n = a0
F:
	if n != 84 {
		goto a
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = H
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b7
	I = 4682143823046901760
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	j = float64(0)
	a2 = Fn10130(m, b+752, b+736)
	a = m.M
	if a2 != 0 {
		d = j
		goto b
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	K = 4682145472314343424
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	a3 = Fn10130(m, b+720, b+704)
	a = m.M
	if a3 != 0 {
		d = j
		goto b
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = L
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	N = 4682148770849226752
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	a4 = Fn10130(m, b+688, b+672)
	a = m.M
	if a4 != 0 {
		d = j
		goto b
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cd
	P = 4682150420116668416
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = O
	a5 = Fn10130(m, b+656, b+640)
	a = m.M
	if a5 != 0 {
		d = j
		goto b
	}
	goto a
i:
	if h != 195 {
		goto G
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	l = aW
H:
	if l != 84 {
		goto a
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = D
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	E = 4682136676221321216
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aK = float64(0)
	aY = Fn10130(m, b+624, b+608)
	a = m.M
	if aY != 0 {
		d = aK
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = F
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b5
	G = 4682296105407348736
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	aZ = Fn10130(m, b+592, b+576)
	a = m.M
	if aZ != 0 {
		d = aK
		goto b
	}
	goto a
G:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	l = aX
	goto H
E:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = a1
	goto F
C:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	o = a7
	goto D
A:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	p = ba
	goto B
y:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	q = bd
	goto z
w:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	r = bh
	goto x
o:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	Fn10157(m, b+3600, b+112, 97528, 5396568)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	bQ = Fn10129(m, b+96, 105704, 4)
	a = m.M
	if bQ != 0 {
		d = k
		goto b
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU&4294967167 != 67 {
		goto I
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cW
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4694306758112313344
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4681425292198150144
	Fn10143(m, b+1408, 3, b+992)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = i
	aH = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn9118(m, b+3600, b+64, b+48, b+32, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b))) = c2
	Fn10015(m, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if t != 84 {
		goto a
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aA
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	aB = 4681807922244616192
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	bO = Fn10130(m, b+208, b+192)
	a = m.M
	if bO != 0 {
		goto c
	}
	goto a
p:
	if g != 195 {
		goto K
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = bL
L:
	if B != 84 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ay
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	az = 4681857400267866112
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	bN = Fn10130(m, b+496, b+480)
	a = m.M
	if bN != 0 {
		goto c
	}
	goto a
r:
	if g != 195 {
		goto M
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = bG
N:
	A = z & 65535
	if A == 83 {
		goto O
	}
	if A != 78 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = as
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cH
	at = 4681821116384149504
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	bI = Fn10130(m, b+400, b+384)
	a = m.M
	if bI != 0 {
		goto c
	}
	goto a
u:
	if g != 195 {
		goto P
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = bC
Q:
	y = x & 65535
	if y == 83 {
		goto R
	}
	if y != 78 {
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ao
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cD
	ap = 4681833760767868928
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bE = Fn10130(m, b+336, b+320)
	a = m.M
	if bE != 0 {
		goto c
	}
	goto a
t:
	if g != 195 {
		goto S
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = bz
T:
	if w != 70 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = am
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cB
	an = 4681838158814380032
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bB = Fn10130(m, b+304, b+288)
	a = m.M
	if bB != 0 {
		goto c
	}
	goto a
s:
	if g != 195 {
		goto U
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = bw
V:
	if v != 66 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cz
	al = 4681525897512091648
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	by = Fn10130(m, b+272, b+256)
	a = m.M
	if by != 0 {
		goto c
	}
	goto a
v:
	if g != 195 {
		goto W
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = bt
X:
	if u != 66 {
		goto a
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ai
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cx
	aj = 4681521499465580544
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	bv = Fn10130(m, b+240, b+224)
	a = m.M
	if bv != 0 {
		goto c
	}
	goto a
q:
	if g != 195 {
		goto Y
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = bp
Z:
	t = s & 65535
	switch t + -65 {
	case 0:
		goto aa
	case 1, 2, 3:
		goto a
	case 4:
		goto ab
	default:
		goto J
	}
Y:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = bq
	goto Z
ab:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	ah = 4681670483291144192
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	bs = Fn10130(m, b+176, b+160)
	a = m.M
	if bs != 0 {
		goto c
	}
	goto a
aa:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	af = 4681456628279541760
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	br = Fn10130(m, b+144, b+128)
	a = m.M
	if br != 0 {
		goto c
	}
	goto a
W:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = bu
	goto X
U:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = bx
	goto V
S:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	w = bA
	goto T
P:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = bD
	goto Q
R:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	ar = 4681835959791124480
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	bF = Fn10130(m, b+368, b+352)
	a = m.M
	if bF != 0 {
		goto c
	}
	goto a
M:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = bH
	goto N
O:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = au
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	av = 4681824414919032832
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	aM = float64(0)
	bJ = Fn10130(m, b+464, b+448)
	a = m.M
	if bJ != 0 {
		d = aM
		goto b
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aw
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cL
	ax = 4681826064186474496
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	bK = Fn10130(m, b+432, b+416)
	a = m.M
	if bK != 0 {
		d = aM
		goto b
	}
	goto a
K:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	B = bM
	goto L
I:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
	Fn9072(m, b+3600, b+80)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	goto f
	goto f
}
func Fn7592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bb, b, bc, bd, Q, c, l, be, n, C, bf, R, S, T, bg, bh int32
	var bi, o, bj, U, p, bk, q, D, bl, V, W, X, bm, Y, r, bn int32
	var s, E, bo, Z, aa, ab, bp, f, t, bq, e, ac, br, bs, bt, bu int32
	var bv, bw, bx, ad, g, by, u, F, bz, ae, af, ag, ah, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, G, H, bJ, ai, h, bK, v, I, bL, aj int32
	var ak, al, am, bM, an, w, bN, x, J, bO, ao, ap, aq, bP, bQ, ar int32
	var y, bR, z, K, bS, as, at, au, bT, bU, av, A, bV, B, L, bW int32
	var aw, ax, ay, bX, bY, bZ, b0 int32
	var d, b1, b2, b3, b4, az, aA, aB, b5, b6, aC, b7, b8, b9, ca, cb int64
	var aD, cc, cd, ce, cf, aE, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, aF, cr, cs, ct, cu, cv, cw, cx, cy, aG, aH, aI, cz, N, aJ int64
	var aK, aL, cA, O, aM, aN, aO, aP, cB, P, aQ, aR, cC, cD, cE, aS int64
	var cF, cG, cH, cI, aT, cJ, cK, aU, cL, cM, cN, aV, cO, cP, cQ, cR int64
	var aW, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aX, c5 int64
	var c6, c7, c8, c9, da, db, aY, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, aZ, a0, dm, dn, do, dp, dq, dr, ds, dt, a1, a2, du, dv, dw int64
	var dx, dy, dz, a3, a4 int64
	var dA, dB, a5, a6, dC, dD, i, dE, dF, j, dG, dH, a7, a8, k, dI float64
	var dJ, dK, a9, ba, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU float64
	bb = m.G0
	b = bb - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bc-(b+896)) < 131073 {
		goto g
	}
	Fn8678(m, b+896)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
g:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	Q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto z
	}
	l = Q
A:
	if l == 0 {
		n = Q
		goto B
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = be
B:
	if n == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[56])))
	if int32(uint32(C)>>16) != n {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + bf
	S = C & 65535
	T = S << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = b2
	dB = *(*float64)(unsafe.Add(a, uint32(R+T+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dB
C:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = az
	Fn10157(m, b+864, b+632, 445024, 3996168)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aB+-1) {
		goto D
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto i
	}
b:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dh
	an = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto E
	}
	w = an
F:
	if w == 0 {
		x = an
		goto G
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bN
G:
	if x == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[57])))
	if int32(uint32(J)>>16) != x {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ao = c + bO
	ap = J & 65535
	aq = ap << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dj
	dQ = *(*float64)(unsafe.Add(a, uint32(ao+aq+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dQ
H:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	Fn9870(m, b+2944, b+120, b+104, b+88)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ar = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dq == 7 {
		goto I
	}
	y = ar
J:
	if y == 0 {
		z = ar
		goto K
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bR
K:
	if z == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[58])))
	if int32(uint32(K)>>16) != z {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	as = c + bS
	at = K & 65535
	au = at << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dr
	dS = *(*float64)(unsafe.Add(a, uint32(as+au+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dS
L:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dv
	Fn9881(m, b+2944, b+56, b+40)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	av = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto M
	}
	A = av
N:
	if A == 0 {
		B = av
		goto O
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = bV
O:
	if B == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[59])))
	if int32(uint32(L)>>16) != B {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aw = c + bW
	ax = L & 65535
	ay = ax << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = dx
	dU = *(*float64)(unsafe.Add(a, uint32(aw+ay+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dU
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	Fn9915(m, l0, b+8)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		m.G0 = b + 2960
		return
	}
a:
	return
z:
	l = base.I32_trunc_sat_f64_u(dA)
	goto A
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	Fn9162(m, b+2944, b+648, 444352, 3996096)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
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
P:
	Fn10017(m, 42, 96824)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = c + l1
	dC = *(*float64)(unsafe.Add(a, uint32(o)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dC
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(o)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	Fn10157(m, b+832, b+600, 450048, 3996240)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ca
	U = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cb == 7 {
		goto Q
	}
	p = U
R:
	if p == 0 {
		q = U
		goto S
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bk
S:
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[60])))
	if int32(uint32(D)>>16) != q {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + bl
	W = D & 65535
	X = W << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cc
	dE = *(*float64)(unsafe.Add(a, uint32(V+X+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dE
T:
	Y = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto U
	}
	r = Y
V:
	if r == 0 {
		s = Y
		goto W
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bn
W:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	j = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if s == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[61])))
	if int32(uint32(E)>>16) != s {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	Z = c + bo
	aa = E & 65535
	ab = aa << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cg
	dG = *(*float64)(unsafe.Add(a, uint32(Z+ab+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dG
X:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cm
	f = b + 720
	t = b + 552
	bq = m.G0
	e = bq - 48
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ac == 6 {
		goto Y
	}
	if ac != 33 {
		goto Z
	}
	cn = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = co
	Fn8721(m, e+32, e+16)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cq
	Fn8779(m, f, e)
	a = m.M
p:
	m.G0 = e + 48
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(aF+-1) {
		goto aa
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto q
	}
	goto c
D:
	if aB == 0 {
		goto b
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b6
	bi = Fn10003(m, b+616)
	a = m.M
	if bi == 0 {
		goto b
	}
	goto i
Q:
	p = base.I32_trunc_sat_f64_u(dD)
	goto R
n:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	Fn9162(m, b+2944, b+584, 448304, 3996312)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto T
U:
	r = base.I32_trunc_sat_f64_u(dF)
	goto V
o:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	Fn9162(m, b+2944, b+568, 447872, 3996384)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(t)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(dH))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[62]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(bt)>>4) & 1)
	goto p
Z:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto p
q:
	Fn9120(m, b+784, 4)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cu
	Fn10157(m, b+768, b+520, 376, 3996456)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cy
	Fn9306(m, b+2944, b+504, b+488)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aG = aD + -1
	if 3 < uint64(aG) {
		goto d
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ab
	}
	aH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aH) {
		goto ac
	}
	aI = aH
ad:
	N = aI
r:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	aJ = aE + -1
	if 3 < uint64(aJ) {
		goto e
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ae
	}
	aK = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aK) {
		goto af
	}
	aL = aK
ag:
	O = aL
s:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	k = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto f
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ah
	}
	aO = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aO) {
		goto ai
	}
	aP = aO
aj:
	P = aP
t:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	cC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aR
	Fn9895(m, b+752, b+472, b+456, b+440, 3, b+696)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if b7 == 0 {
		goto ak
	}
	ad = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cE == 7 {
		goto al
	}
	g = ad
am:
	if g == 0 {
		u = ad
		goto an
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	u = by
an:
	if u == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[63])))
	if int32(uint32(F)>>16) != u {
		goto u
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	bz = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ae = c + bz
	af = F & 65535
	ag = 3
	ah = af << (uint(ag) % 32)
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(ae+ah+F&65528)+8)) = dJ
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ah&524224))) = uint8(aS)
	if uint32(base.I32_wrap_i64(aS)) < uint32(ag) {
		goto v
	}
	Fn10056(m, g)
	a = m.M
v:
	dK = *(*float64)(unsafe.Add(a, uint32(o)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dK
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(o)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	cK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cK
	Fn10157(m, b+2944, b+392, 447848, 3996600)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cL
	if base.I32_wrap_i64(aU) != 6 {
		goto ao
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn8778(m, b+680, b+312)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	if 1 < uint64(aV+-1) {
		goto ap
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+680))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto w
	}
x:
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	G = Fn10049(m, bI, 72)
	a = m.M
	H = c + G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = base.F64_convert_i32_u(G)
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c7
	Fn9302(m, b+2944, b+216, b+200, b+184)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
aq:
	dM = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	da = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = da
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dM
ar:
	if cJ == 0 {
		goto P
	}
	ai = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == 7 {
		goto as
	}
	h = ai
at:
	if h == 0 {
		v = ai
		goto au
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	v = bK
au:
	if v == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[64])))
	if int32(uint32(I)>>16) != v {
		goto y
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+824))
	bL = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aj = c + bL
	ak = I & 65535
	al = 3
	am = ak << (uint(al) % 32)
	dO = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(aj+am+I&65528)+8)) = dO
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+am&524224))) = uint8(aY)
	if uint32(base.I32_wrap_i64(aY)) < uint32(al) {
		goto b
	}
	Fn10056(m, h)
	a = m.M
	goto b
aa:
	if aF == 0 {
		goto c
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cs
	bu = Fn10003(m, b+536)
	a = m.M
	if bu == 0 {
		goto c
	}
	goto q
d:
	N = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
ab:
	if base.F64_ge(i, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
av:
	cz = Fn9997(m, i)
	a = m.M
	N = cz
	goto r
ac:
	aI = 9221120237041090560
	goto ad
e:
	O = aE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
ae:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
aw:
	cA = Fn9997(m, j)
	a = m.M
	O = cA
	goto s
af:
	aL = 9221120237041090560
	goto ag
f:
	P = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
ah:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
ax:
	cB = Fn9997(m, k)
	a = m.M
	P = cB
	goto t
ai:
	aP = 9221120237041090560
	goto aj
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	g = base.I32_trunc_sat_f64_u(dI)
	goto am
u:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cI
	Fn9166(m, b+2944, b+424, 443848, b+408, 3996528, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto v
ao:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cY
	Fn10157(m, b+736, b+376, 207472, 6225720)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c4
	Fn9870(m, b+816, b+360, b+344, b+328)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ar
w:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	Fn10157(m, b+2944, b+280, 207472, 3996672)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dL
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	cS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	Fn9870(m, b+2944, b+264, b+248, b+232)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto aq
ap:
	if aV == 0 {
		goto x
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	bC = Fn10003(m, b+296)
	a = m.M
	if bC == 0 {
		goto x
	}
	goto w
as:
	h = base.I32_trunc_sat_f64_u(dN)
	goto at
y:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	Fn9166(m, b+2944, b+168, 450840, b+152, 3996744, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
E:
	w = base.I32_trunc_sat_f64_u(dP)
	goto F
j:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	Fn9162(m, b+2944, b+136, 443768, 3996816)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto H
I:
	y = base.I32_trunc_sat_f64_u(dR)
	goto J
k:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dt
	Fn9162(m, b+2944, b+72, 451088, 3996888)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto L
M:
	A = base.I32_trunc_sat_f64_u(dT)
	goto N
l:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	Fn9162(m, b+2944, b+24, 441472, 3996960)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, aN, L, c, e, aO, f, x, aP, N, O, P, aQ, aR int32
	var Q, g, aS, h, y, aT, R, S, T, aU, aV, aW, aX, U, i, aY int32
	var j, z, aZ, V, W, X, a0, Y, k, a1, l, A, a2, Z, aa, ab int32
	var a3, a4, a5, ac, n, a6, o, B, a7, ad, ae, af, a8, a9, ba, bb int32
	var bc, bd, be, ag, p, bf, q, C, bg, ah, ai, aj, bh, bi, ak, r int32
	var bj, s, D, bk, al, am, an, bl, bm, ao, t, bn, u, E, bo, ap int32
	var aq, ar, bp, bq, br, bs, bt, bu, bv, bw int32
	var d, bx, by, bz, bA, bB, bC, as, at, au, av, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, aw, ax, bN, bO, ay, az, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, v, aA, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aB int64
	var w, aC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, F, G, aD, aE, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, H, I, aF, aG, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, J, K, aH, aI, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, aJ, aK, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK float64
	var dL float64
	aL = m.G0
	b = aL - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+1200)) < 131073 {
		goto b
	}
	Fn8678(m, b+1200)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = by
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto m
	}
	e = L
n:
	if e == 0 {
		f = L
		goto o
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aO
o:
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[65])))
	if int32(uint32(x)>>16) != f {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	N = c + aP
	O = x & 65535
	P = O << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bA
	dw = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dw
p:
	as = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = au
	av = 4681656189639983104
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = av
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bF
	Fn9876(m, l0, b+816, b+800, b+784, b+768)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bI
	Q = 0
	dx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto q
	}
	g = Q
r:
	if g == 0 {
		h = Q
		goto s
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aS
s:
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[66])))
	if int32(uint32(y)>>16) != h {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	R = c + aT
	S = y & 65535
	T = S << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bK
	dy = *(*float64)(unsafe.Add(a, uint32(R+T+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dy
t:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aw
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bO
	Fn10157(m, b+1120, b+736, 133880, 3378552)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ay
	az = 4681658938419052544
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = az
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ay
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bR
	Fn9876(m, b+1136, b+720, b+704, b+688, b+672)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bW
	Fn10157(m, b+1184, b+656, 3152, 3378624)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bY
	U = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 7 {
		goto u
	}
	i = U
v:
	if i == 0 {
		j = U
		goto w
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aY
w:
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[67])))
	if int32(uint32(z)>>16) != j {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + aZ
	W = z & 65535
	X = W << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b0
	dA = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dA
x:
	v = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v
	if v == 0 {
		goto f
	}
	if v != 7 {
		goto y
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.I32_trunc_sat_f64_u(dB) == 0 {
		goto f
	}
y:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b4
	Y = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b5 == 7 {
		goto z
	}
	k = Y
A:
	if k == 0 {
		l = Y
		goto B
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a1
B:
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[68])))
	if int32(uint32(A)>>16) != l {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Z = c + a2
	aa = A & 65535
	ab = aa << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b6
	dD = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dD
C:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	Fn10157(m, b+1072, b+608, 128016, 3378840)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	Fn9870(m, b+1056, b+592, b+576, b+560)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ac = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l1)))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cj == 7 {
		goto D
	}
	n = ac
E:
	if n == 0 {
		o = ac
		goto F
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a6
F:
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[69])))
	if int32(uint32(B)>>16) != o {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ad = c + a7
	ae = B & 65535
	af = ae << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ck
	dF = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dF
G:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cq
	Fn10157(m, b+1024, b+528, 128040, 3378984)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ct
	Fn9870(m, b+1008, b+512, b+496, b+480)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cC
	Fn9874(m, b+1088, b+464, b+448, b+432)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aB
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	aC = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cG
	Fn9874(m, b+1168, b+416, b+400, b+384)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if bd == 0 {
		goto H
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cK
	Fn9166(m, b+1152, b+368, 3152, b+352, 3379056, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cO
	ag = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l1)))
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cP == 7 {
		goto I
	}
	p = ag
J:
	if p == 0 {
		q = ag
		goto K
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bf
K:
	if q == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[70])))
	if int32(uint32(C)>>16) != q {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ah = c + bg
	ai = C & 65535
	aj = ai << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cQ
	dH = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dH
L:
	F = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = F
	aD = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cY
	Fn9933(m, b+976, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c0
	ak = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c1 == 7 {
		goto M
	}
	r = ak
N:
	if r == 0 {
		s = ak
		goto O
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bj
O:
	if s == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[71])))
	if int32(uint32(D)>>16) != s {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	al = c + bk
	am = D & 65535
	an = am << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c2
	dJ = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dJ
P:
	H = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = H
	aF = 4686498713726615552
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	Fn9933(m, b+976, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dc
	ao = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dd == 7 {
		goto Q
	}
	t = ao
R:
	if t == 0 {
		u = ao
		goto S
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bn
S:
	if u == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[72])))
	if int32(uint32(E)>>16) != u {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ap = c + bo
	aq = E & 65535
	ar = aq << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = de
	dL = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dL
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = J
	aH = 4687640281674153984
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	Fn9933(m, b+976, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if br == 0 {
		goto T
	}
	dn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	Fn9166(m, b+976, b+48, 3152, b+32, 3379344, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ds
	aJ = 4683840094610653184
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aK
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn8736(m, b+976, b+16, b)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		m.G0 = b + 3248
		return
	}
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(dv)
	goto n
c:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
	Fn9162(m, b+976, b+832, 244464, 3378408)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(dx)
	goto r
d:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	Fn9162(m, b+976, b+752, 244464, 3378480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto t
u:
	i = base.I32_trunc_sat_f64_u(dz)
	goto v
e:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b2
	Fn9162(m, b+976, b+640, 45304, 3378696)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto x
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = base.I32_trunc_sat_f64_u(dC)
	goto A
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	Fn9162(m, b+976, b+624, 262328, 3378768)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto C
D:
	n = base.I32_trunc_sat_f64_u(dE)
	goto E
h:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cm
	Fn9162(m, b+976, b+544, 262328, 3378912)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto G
I:
	p = base.I32_trunc_sat_f64_u(dG)
	goto J
i:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cS
	Fn9162(m, b+976, b+336, 267784, 3379128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto L
M:
	r = base.I32_trunc_sat_f64_u(dI)
	goto N
j:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c4
	Fn9162(m, b+976, b+240, 267784, 3379200)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto P
Q:
	t = base.I32_trunc_sat_f64_u(dK)
	goto R
k:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	Fn9162(m, b+976, b+144, 267784, 3379272)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, aY, c, w, e, aZ, f, a0, g, x, a1, K, L int32
	var N, a2, a3, a4, a5, a6, O, P, a7, Q, R, a8, h, i, S, a9 int32
	var ba, bb, T, bc, U, j, bd, k, y, be, V, W, X, bf, bg, bh int32
	var bi, bj, bk, bl, l, bm, n, z, bn, Y, Z, aa, bo, bp, bq, br int32
	var bs, bt, bu, bv, ab, o, bw, p, A, bx, ac, ad, ae, by, bz, af int32
	var q, bA, r, B, bB, ag, ah, ai, bC, bD, bE, bF, aj, s, bG, t int32
	var C, bH, ak, al, am, bI, bJ, an, u, bK, v, D, bL, ao, ap, aq int32
	var bM, bN, bO, bP int32
	var d, ar, bQ, bR, bS, bT, bU, bV, as, at, au, av, aw, ax, ay, bW int64
	var bX, bY, bZ, b0, b1, az, b2, b3, b4, b5, b6, b7, b8, aA, aB, aC int64
	var aD, aE, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aF, aG, aH int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, aI int64
	var aJ, aK, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, aL, aM, cQ, cR, cS, cT, cU, cV, cW, cX, E, F, aN int64
	var aO, cY, cZ, c0, c1, c2, c3, c4, c5, aP, aQ, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, G, H, aR, aS, dk, dl, dm int64
	var dn, do, dp, I, J, aT, aU, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ float64
	var dK, dL, dM, dN float64
	aV = m.G0
	b = aV - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aW-(b+992)) < 131073 {
		goto b
	}
	Fn8678(m, b+992)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	d = 0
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
	aY = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn10114(m, l1, 1)
	a = m.M
	e = c + w
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = du
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto k
	}
	Fn10056(m, w)
	a = m.M
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	Fn9907(m, b+816, b+736)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto l
	}
	f = 0
m:
	if f == 0 {
		g = aY
		goto n
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = a0
n:
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[73])))
	if int32(uint32(x)>>16) != g {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + a1
	L = x & 65535
	N = L << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bT
	dw = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dw
o:
	as = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	Fn10157(m, b+960, b+704, 263216, 3398712)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a4 != 72 {
		goto p
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dx))+12))
	if a5 == 0 {
		goto q
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = au
	Fn10157(m, b+896, b+624, 111680, 3398784)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ax
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	P = c + O
	dy = *(*float64)(unsafe.Add(a, uint32(P)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dy
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	bW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	bY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bY
	Fn9870(m, b+928, b+608, b+592, b+576)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
r:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b8
s:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cf
	U = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto t
	}
	j = U
u:
	if j == 0 {
		k = U
		goto v
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bd
v:
	if k == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[74])))
	if int32(uint32(y)>>16) != k {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	V = c + be
	W = y & 65535
	X = W << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	dC = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dC
w:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aF
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[19]))
	bi = Fn10113(m, bh+2088, w)
	a = m.M
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bi)
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	Fn9870(m, b+816, b+496, b+480, b+464)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cq
	bk = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bk == 0 {
		goto x
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	Fn9166(m, b+880, b+448, 127048, b+432, 3399000, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto y
	}
	l = 0
z:
	if l == 0 {
		n = bg
		goto A
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bm
A:
	if n == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[75])))
	if int32(uint32(z)>>16) != n {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Y = c + bn
	Z = z & 65535
	aa = Z << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	dE = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dE
B:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	Fn10157(m, b+816, b+400, 263216, 3399144)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aK
	cz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cz
	if base.I32_wrap_i64(aK) != 72 {
		goto C
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dF))+12))
	if bq == 0 {
		goto D
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cB
	Fn10157(m, b+912, b+336, 212544, 3399216)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
	Fn9881(m, b+816, b+320, b+304)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cH
E:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cN
F:
	ab = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto G
	}
	o = ab
H:
	if o == 0 {
		p = ab
		goto I
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bw
I:
	if p == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[76])))
	if int32(uint32(A)>>16) != p {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ac = c + bx
	ad = A & 65535
	ae = ad << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cV
	dH = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dH
J:
	E = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	aN = 4636174341401214976
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	Fn9870(m, b+816, b+256, b+240, b+224)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c1
	af = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto K
	}
	q = af
L:
	if q == 0 {
		r = af
		goto M
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bA
M:
	if r == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[77])))
	if int32(uint32(B)>>16) != r {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + bB
	ah = B & 65535
	ai = ah << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c3
	dJ = *(*float64)(unsafe.Add(a, uint32(ag+ai+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dJ
N:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aP
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c7
	Fn9881(m, b+816, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c9
	bE = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bE == 0 {
		goto O
	}
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	Fn9166(m, b+816, b+160, 97168, b+144, 3399432, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = df
	aj = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto P
	}
	s = aj
Q:
	if s == 0 {
		t = aj
		goto R
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bG
R:
	if t == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[78])))
	if int32(uint32(C)>>16) != t {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ak = c + bH
	al = C & 65535
	am = al << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dh
	dL = *(*float64)(unsafe.Add(a, uint32(ak+am+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dL
S:
	G = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	aR = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn9870(m, b+816, b+112, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	an = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto T
	}
	u = an
U:
	if u == 0 {
		v = an
		goto V
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bK
V:
	if v == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[79])))
	if int32(uint32(D)>>16) != v {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ao = c + bL
	ap = D & 65535
	aq = ap << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dn
	dN = *(*float64)(unsafe.Add(a, uint32(ao+aq+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = dN
j:
	I = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = J
	aT = 4681503357523722240
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		m.G0 = b + 3040
		return
	}
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(dv)
	goto m
c:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bV
	Fn9162(m, b+816, b+720, 245536, 3398640)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto o
p:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	Fn10157(m, b+864, b+688, 111680, 6204552)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	T = c + bb
	dA = *(*float64)(unsafe.Add(a, uint32(T)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dA
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aD
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(T)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	cb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cb
	Fn9870(m, b+944, b+672, b+656, b+640)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto s
q:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(Q)
	R = c + Q
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1168)))
	dz = *(*float64)(unsafe.Add(a, uint32(R)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	h = Fn10049(m, a8, 72)
	a = m.M
	i = c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b1
	Fn10109(m, h, S, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(h)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	Fn9301(m, b+816, b+544, b+528)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b6
	goto r
t:
	j = base.I32_trunc_sat_f64_u(dB)
	goto u
d:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cj
	Fn9162(m, b+816, b+512, 292560, 3398856)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto w
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = base.I32_trunc_sat_f64_u(dD)
	goto z
e:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	Fn9162(m, b+816, b+416, 245536, 3399072)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto B
C:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cP
	Fn10157(m, b+816, b+384, 212544, 6204624)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cR
	Fn9881(m, b+816, b+368, b+352)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cT
	goto F
D:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cJ
	Fn8734(m, b+816, b+288)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cL
	goto E
G:
	o = base.I32_trunc_sat_f64_u(dG)
	goto H
f:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	Fn9162(m, b+816, b+272, 268080, 3399288)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto J
K:
	q = base.I32_trunc_sat_f64_u(dI)
	goto L
g:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	Fn9162(m, b+816, b+208, 294576, 3399360)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto N
P:
	s = base.I32_trunc_sat_f64_u(dK)
	goto Q
h:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	Fn9162(m, b+816, b+128, 264544, 3399504)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto S
T:
	u = base.I32_trunc_sat_f64_u(dM)
	goto U
i:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	Fn9162(m, b+816, b+64, 245008, 3399576)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn9218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, au, bg, bh, dh, di, dj, z, dk, dl, dm, dn, h, do, av, dp int64
	var A, dq, dr, ds, dt, du, dv, dw, dx, bi, dy, dz, bj, dA, dB, bk int64
	var dC, dD, bl, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, aw, dP int64
	var R, dQ, bm, dR, dS, dT, dU, dV, ax, l, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, bn, bo, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, e int64
	var ej, b, ek, bp, el, p, ay, bq, q, S, az, br, bs, bt, bu, aA int32
	var bv, aB, B, bw, bx, by, bz, T, aC, C, bA, bB, bC, aD, aE, bD int32
	var bE, bF, bG, bH, aF, U, bI, bJ, em, bK, V, aG, en, bL, aH, bM int32
	var bN, D, bO, bP, i, r, bQ, bR, c, eo, bS, E, ep, eq, er, bT int32
	var g, F, aI, aJ, s, bU, W, bV, es, et, bW, bX, G, aK, eu, bY int32
	var ev, bZ, aL, aM, X, b0, b1, b2, Y, aN, Z, ew, b3, H, b4, b5 int32
	var ex, b6, b7, ey, b8, aO, ez, eA, b9, aP, ca, cb, I, cc, eB, eC int32
	var aQ, aR, aS, eD, cd, eE, t, eF, ce, eG, eH, eI, aa, aT, eJ, eK int32
	var cf, cg, ch, ci, cj, u, eL, aU, aV, eM, ck, v, aW, cl, cm, ab int32
	var ac, aX, eN, cn, ad, aY, w, eO, eP, eQ, eR, eS, J, co, ae, aZ int32
	var eT, cp, cq, cr, cs, eU, a0, ct, cu, cv, cw, cx, cy, cz, eV, cA int32
	var cB, cC, a1, eW, af, cD, eX, cE, cF, eY, cG, cH, a2, a3, eZ, K int32
	var cI, cJ, cK, cL, e0, e1, e2, e3, e4, e5, cM, cN, cO, e6, e7, e8 int32
	var e9, cP, fa, fb, L, ag, a4, cQ, cR, fc, cS, ah, fd, ai, aj, cT int32
	var N, cU, cV, O, a5, fe, a6, a7, ff, cW, cX, cY, x, cZ, a8, fg int32
	var fh, fi, c0, fj, fk, fl, fm, fn, fo, c1, c2, fp, c3, ak, c4, c5 int32
	var c6, c7, fq, c8, al, fr, am, an, c9, P, da, db, Q, a9, fs, ba int32
	var bb, ft, dc, dd, fu, fv, fw, fx int32
	var bc, fy, ao, d, fz, bd, fA, n, y, fB, fC, de, fD, ap, o, fE float64
	var aq, fF, ar, j, be, fG, fH, df, fI, dg, fJ, as, fK, at, k, fL float64
	var f float64
	_, _ = eo, ep
	bf = 0
	ej = m.G0
	b = ej - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(au) != 7 {
		ao = bc
		z = au
		goto o
	}
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		ao = bc
		z = au
		goto o
	}
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bh = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn9293(m, b+496, b+432, b+416)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+496))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ao = fy
	z = dj
o:
	bp = base.I32_wrap_i64(z)
	if bp != 5 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ao
p:
	h = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = h
	do = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l2))) = do
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = base.I32_wrap_i64(h)
	if p == 5 {
		i = 0
		goto q
	}
	ay = base.I32_trunc_sat_f64_u(d)
	bq = 2147483647
	if uint32(ay) < uint32(bq) {
		goto P
	}
	q = bq
Q:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(S+ay)))
	if p != 67 {
		goto R
	}
	br = 1
	bs = az << (uint(br) % 32)
	if br <= bs {
		goto S
	}
	D = 374761393
i:
	bO = (int32(uint32(D)>>15) ^ D) * -2048144777
	bP = (int32(uint32(bO)>>13) ^ bO) * -1028477379
	i = int32(uint32(bP)>>16) ^ bP
q:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dp
	if av == 0 {
		goto d
	}
	r = base.I32_trunc_sat_f64_u(d)
	bQ = 2147483647
	if uint32(r) < uint32(bQ) {
		goto T
	}
	bR = bQ
U:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fz = *(*float64)(unsafe.Add(a, uint32(b)+464))
	eo = base.B2i32(p != 5)
	bd = fz
	A = av
V:
	bS = base.I32_trunc_sat_f64_u(bd)
	if A != 7 {
		goto W
	}
	if bS == 0 {
		goto d
	}
W:
	E = base.I32_wrap_i64(A)
	ep = base.B2i32(E != 33)
	if E != 33 {
		goto X
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dv
	Fn9294(m, l0, b+208, b+192, b+176)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
j:
	m.G0 = b + 528
	return
b:
	return
O:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ao
	if bp&-129 == 67 {
		dk = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
		goto p
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dn
	Fn9072(m, b+496, b+400)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	goto p
P:
	q = ay
	goto Q
R:
	aF = az + q
	if az < 4 {
		V = q
		aG = 374761393
		goto Y
	}
	U = q
	bI = 374761393
Z:
	bJ = U + 4
	em = *(*int32)(unsafe.Add(a, uint32(S+4+U)))
	bK = base.I32_rotl(em*-1028477379+bI, int32(17)) * 668265263
	if U+8 <= aF {
		U = bJ
		bI = bK
		goto Z
	}
	V = bJ
	aG = bK
Y:
	if aF == V {
		aH = aG
		goto aa
	}
	en = *(*int32)(unsafe.Add(a, uint32(S+V)+4))
	bL = -1
	aH = base.I32_rotl(en&int32(int64(bL<<(uint((aF-V)<<3)%32))^int64(bL))*-1028477379+aG, int32(17)) * 668265263
aa:
	bM = (int32(uint32(aH)>>15) ^ aH) * -2048144777
	bN = (int32(uint32(bM)>>13) ^ bM) * -1028477379
	i = int32(uint32(bN)>>16) ^ bN
	goto q
S:
	bt = bs + q
	bu = 0
	aA = bu
	bv = bu
	aB = 374761393
	B = q + 2
ab:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(S+B+2))))
	bx = int32(int64(bw&255<<(uint(aA)%32)) | int64(bv))
	by = aA + 8
	if by != 32 {
		T = by
		aC = bx
		C = aB
		goto ac
	}
	bz = 0
	T = bz
	aC = bz
	C = base.I32_rotl(bx*-1028477379+aB, int32(17)) * 668265263
ac:
	bA = int32(uint32(bw) >> 8)
	if bA == 0 {
		aD = T
		aE = aC
		goto ad
	}
	bB = int32(int64(bA<<(uint(T)%32)) | int64(aC))
	bC = T + 8
	if bC == 32 {
		goto ae
	}
	aD = bC
	aE = bB
ad:
	if bt <= B {
		goto af
	}
	bF = aD
	bG = aE
	bH = C
ag:
	aA = bF
	bv = bG
	aB = bH
	B = B + 2
	goto ab
af:
	if aD == 0 {
		D = C
		goto i
	}
	D = base.I32_rotl(aE*-1028477379+C, int32(17)) * 668265263
	goto i
ae:
	bD = base.I32_rotl(bB*-1028477379+C, int32(17)) * 668265263
	bE = 0
	if B < bt {
		bF = bE
		bG = bE
		bH = bD
		goto ag
	}
	D = bD
	goto i
d:
	if p != 1 {
		goto ah
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < L {
		goto ai
	}
	if L == 67 {
		goto r
	}
	if L != 72 {
		goto s
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	x = base.I32_trunc_sat_f64_u(d)
aj:
	if 2147483646 < uint32(x) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(x)) != 0 {
		goto u
	}
	be = float64(0)
	ax = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	fG = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = cZ + base.I32_trunc_sat_f64_u(fG)
	fg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(fg) <= uint32(x) {
		f = be
		e = ax
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(fh) <= uint32(x) {
		f = be
		e = ax
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	l = *(*int64)(unsafe.Add(a, uint32(cZ+fi+x<<3)))
	if l == 0 {
		f = be
		e = ax
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto ak
	}
	f = base.F64_reinterpret_i64(l)
	e = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	goto j
T:
	bR = r
	goto U
X:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dx
	Fn9295(m, b+512, b+384)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto b
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bT = base.I32_trunc_sat_f64_u(fA)
	if bT == 0 {
		goto a
	}
	g = c + bT
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if F != 0 {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = aI * 20
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bU = aJ + s
	if p != 5 {
		goto am
	}
	if aJ < 1 {
		goto a
	}
	W = s
an:
	bV = c + W
	es = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	if es != bR {
		goto ao
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bV+18))))
	if et&255 == 5 {
		t = W
		goto e
	}
ao:
	bW = W + 20
	if bW < bU {
		W = bW
		goto an
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	dI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dI
	if E == 7 {
		goto v
	}
	if E != 33 {
		goto ap
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dK
	Fn9297(m, b+496, b+240)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto b
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	fB = *(*float64)(unsafe.Add(a, uint32(b)+496))
	de = fB
	aw = dL
aq:
	if base.I32_wrap_i64(aw) != 0 {
		ap = de
		R = aw
		goto ar
	}
as:
	Fn9435(m, b+512, E)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	fD = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ap = fD
	R = dP
ar:
	if base.I32_trunc_sat_f64_u(ap) == bS {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	if R != 0 {
		bd = ap
		A = R
		goto V
	}
	goto d
w:
	cJ = cI & 65535
	if cJ != 0 {
		goto at
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cL = K * 20
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+cK+cL+16))))
	if e0&1 == 0 {
		goto d
	}
	cM = cK
	cN = cL + 8
au:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	cO = *(*int32)(unsafe.Add(a, uint32(c+cN+cM)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(cO)
	if cO != 0 {
		goto av
	}
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto j
k:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	K = a3 + -1
	cI = eZ
	goto w
x:
	if a2 == 0 {
		goto a
	}
	a3 = a2
	goto k
y:
	if base.F64_lt(y, float64(0)) != 0 {
		goto aw
	}
	cG = 2147483647
ax:
	if base.F64_ne(y, y) != 0 {
		goto ay
	}
	cH = cG
az:
	a2 = cH
	goto x
al:
	if p != 5 {
		goto aA
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if ce == 0 {
		goto a
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[80]))
	eI = *(*int32)(unsafe.Add(a, uint32(c+eH+F*24)+8))
	aa = c + 17 + eI
	aT = eG
aB:
	eJ = *(*int32)(unsafe.Add(a, uint32(aa+-5)))
	if eJ != r {
		goto aC
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if eK&255 == 5 {
		K = aT
		cI = F
		goto w
	}
aC:
	cf = aT + 1
	if ce != cf {
		aa = aa + 12
		aT = cf
		goto aB
	}
	goto a
e:
	if t == 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(t-eF), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto y
	}
	a2 = base.I32_trunc_sat_f64_s(y)
	goto x
am:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bX&8 != 0 {
		goto aD
	}
	if aJ < 1 {
		goto a
	}
	G = s
aE:
	aK = c + G
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if eu != i {
		goto aF
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if bY == r {
		t = G
		goto e
	}
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(aK+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	dy = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
	ev = Fn10130(m, b+304, b+288)
	a = m.M
	if ev != 0 {
		t = G
		goto e
	}
aF:
	bZ = G + 20
	if bZ < bU {
		G = bZ
		goto aE
	}
	goto a
aD:
	if bX&32 == 0 {
		goto aG
	}
	aL = c + s
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	X = aM & 31
	b0 = int32(1) << (uint(aM) % 32)
	if b0 < 16 {
		Y = 0
		goto z
	}
	if 15 < uint32(X) {
		goto aH
	}
	n = base.F64_convert_i32_u(int32(5) << (uint(X) % 32))
aI:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto A
	}
	Y = base.I32_trunc_sat_f64_s(n)
z:
	aN = int32(int64(aL) + int64(int32(20)<<(uint(aM)%32)))
	if Y == 0 {
		goto aJ
	}
	base.MemoryFill(m, aN, int32(0), Y)
aJ:
	if aI < 1 {
		goto aK
	}
	Z = 0
aL:
	ew = *(*int32)(unsafe.Add(a, uint32(aL+Z*20)))
	b3 = ew
aM:
	H = b3 & int32(int64(int32(2)<<(uint(X)%32))+int64(int32(-1)))
	if b0 < 32769 {
		goto aN
	}
	b4 = 2
	b5 = aN + int32(uint32(H)>>(uint(b4)%32))*20 + H<<(uint(b4)%32)&12
	ex = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ex != 0 {
		goto B
	}
	b6 = Z + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	aO = b6
aO:
	if aO != aI {
		Z = aO
		goto aL
	}
aK:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	eA = ez & 223
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(eA)
aG:
	b9 = c + s
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+19)))
	ca = int32(int64(b9) + int64(int32(20)<<(uint(aP)%32)))
	cb = i
aP:
	I = cb & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aP)%32) < 32769 {
		goto aQ
	}
	cc = 2
	eB = *(*int32)(unsafe.Add(a, uint32(ca+int32(uint32(I)>>(uint(cc)%32))*20+I<<(uint(cc)%32)&12)))
	aQ = eB
aR:
	if aQ == 0 {
		goto a
	}
	aR = s + -20 + aQ*20
	aS = c + aR
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eD != i {
		goto aS
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cd == r {
		t = aR
		goto e
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	dA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dB
	eE = Fn10130(m, b+336, b+320)
	a = m.M
	if eE != 0 {
		t = aR
		goto e
	}
aS:
	cb = I + 1
	goto aP
A:
	if base.F64_lt(n, float64(0)) != 0 {
		goto aT
	}
	b1 = 2147483647
aU:
	if base.F64_ne(n, n) != 0 {
		goto aV
	}
	b2 = b1
aW:
	Y = b2
	goto z
aH:
	n = base.F64_convert_i32_s(int32(10) << (uint(X) % 32))
	goto aI
aT:
	b1 = -2147483648
	goto aU
aV:
	b2 = 0
	goto aW
aX:
	b8 = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(b8)
	aO = b8
	goto aO
B:
	b3 = H + 1
	goto aM
aN:
	b7 = aN + H>>3*20 + H<<1&14
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if ey == 0 {
		goto aX
	}
	goto B
aQ:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ca+I>>3*20+I<<1&14))))
	aQ = eC
	goto aR
aA:
	if F == 1 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, _consts[80]))
	ch = F * 24
	ci = cg + ch
	cj = c + ci
	u = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+6)))
	if 11 < uint32(u) {
		goto aY
	}
	if u == 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	aU = c + eL + 8
	aV = 0
aZ:
	eM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eM == i {
		goto a0
	}
	ck = aV + 1
	if u != ck {
		aU = aU + 12
		aV = ck
		goto aZ
	}
	goto a
C:
	eX = *(*int32)(unsafe.Add(a, uint32(c+cD+ch)+8))
	cE = c + eX + af*12
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF == r {
		a3 = af
		goto k
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(cE+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(cF)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	dC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dD
	eY = Fn10130(m, b+368, b+352)
	a = m.M
	if eY == 0 {
		goto a
	}
	a3 = af
	goto k
a0:
	af = aV + 1
	cD = cg
	goto C
aY:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = v + ci
	cl = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ab = 32
a1:
	ac = ab << 1
	if ab < u<<1 {
		ab = ac
		goto a1
	}
	aX = ab + -1
	if cl != 0 {
		ct = cl
		goto a2
	}
	if uint32(ac) < 8193 {
		goto a3
	}
	eN = Fn10019(m, ac, 0)
	a = m.M
	J = eN
l:
	co = 2147483647
	if uint32(J) < uint32(co) {
		goto a4
	}
	ae = co
a5:
	if u < 1 {
		goto a6
	}
	aZ = 0
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(v+cm+8+aZ*12)))
	cp = eT
a8:
	cq = cp & aX
	cr = 1
	cs = v + ae + cq<<(uint(cr)%32)
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	if eU != 0 {
		cp = cq + cr
		goto a8
	}
	a0 = aZ + 1
	*(*uint16)(unsafe.Add(a, uint32(cs))) = uint16(a0)
	if a0 < u {
		aZ = a0
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = ae
	ct = ae
a2:
	cu = v + ct
	cv = i & aX
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cu+cv<<1))))
	if cw == 0 {
		goto D
	}
	cx = cw
	cy = cv
a9:
	cz = cx & 65535
	eV = *(*int32)(unsafe.Add(a, uint32(v+cm+-4+cz*12)))
	if eV == i {
		goto ba
	}
	cA = 1
	cB = (cy + cA) & aX
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cu+cB<<(uint(cA)%32)))))
	if cC == 0 {
		goto D
	}
	cx = cC
	cy = cB
	goto a9
E:
	if a1 == 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, _consts[80]))
	af = a1
	cD = eW
	goto C
a3:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>3))+uint32(_consts[81]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[82]))))
	aY = cn * 12
	w = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[83])))
	eO = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
	if uint32(eO) <= uint32(w) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[83]))) = w + ad
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[85]))
	eR = 254
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(w)>>4)))) = uint8(eR)
	if ad == eP {
		J = w
		goto l
	}
	base.MemoryFill(m, v+w, int32(0), ad)
	J = w
	goto l
bb:
	eS = Fn10019(m, ad, 0)
	a = m.M
	J = eS
	goto l
a4:
	ae = J
	goto a5
D:
	a1 = 0
	goto E
ba:
	a1 = cz
	goto E
aw:
	cG = -2147483648
	goto ax
ay:
	cH = 0
	goto az
at:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[80]))
	e3 = *(*int32)(unsafe.Add(a, uint32(c+e2+cJ*24)+8))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+e3+K*12+16))))
	if e4&1 == e1 {
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cM = e5
	cN = K<<3 + K&-8 + 8
	goto au
av:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dH
	Fn9881(m, l0, b+272, b+256)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto b
	}
	goto j
v:
	fC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cP = c + base.I32_trunc_sat_f64_u(fC)
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(cP)+5)))
	fa = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	de = base.F64_convert_i32_s(fa)
	aw = dO
	goto aq
ap:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dN
	Fn9295(m, b+512, b+224)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if e9 != 7 {
		goto as
	}
	goto v
f:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+520))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = fL
	e = ei
	goto c
ah:
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eh
	Fn9290(m, b+512, b+160, b+144)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	goto f
s:
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed
	Fn9290(m, b+512, b+16, b)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto b
	}
	goto f
bc:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto F
	}
	ak = base.I32_trunc_sat_f64_u(d)
bd:
	bo = 0
	dg = float64(0)
	if base.F64_ne(d, base.F64_convert_i32_u(ak)) != 0 {
		f = dg
		e = bo
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c5 = c4 + base.I32_trunc_sat_f64_u(fJ)
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 != -1 {
		dd = c6
		goto be
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d8
	c7 = b + 128
	as = float64(0)
	fq = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	fK = *(*float64)(unsafe.Add(a, uint32(c7)))
	al = c8 + base.I32_trunc_sat_f64_u(fK)
	fr = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c8+(fr-am)+-4)))
	if an < fq {
		k = as
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if -1 < c9 {
		bb = c9
		goto G
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	P = base.I32_wrap_i64(d9)
	if 83 <= P {
		goto bf
	}
	Q = 1
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if -1 < a9 {
		goto bg
	}
	if an < am {
		k = as
		goto g
	}
	at = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(Q)))
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto H
	}
	ba = base.I32_trunc_sat_f64_s(at)
bh:
	if ba < 0 {
		k = as
		goto g
	}
	bb = ba
G:
	k = base.F64_convert_i32_u(bb)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto I
	}
	dc = base.I32_trunc_sat_f64_s(k)
bi:
	dd = dc
be:
	if uint32(dd) <= uint32(ak) {
		f = dg
		e = bo
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c4+fu+ak)+4)))
	f = base.F64_convert_i32_u(fv)
	e = 1
	goto c
J:
	if (base.F64_lt(o, float64(0))|base.F64_ge(o, base.F64_convert_i32_s(cX))^-1)&base.F64_eq(base.F64_trunc(df), o) != 0 {
		goto bj
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	Fn9290(m, b+496, b+80, b+64)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+496))
	f = fI
	e = d6
	goto c
K:
	fH = *(*float64)(unsafe.Add(a, uint32(b)+512))
	df = fH
	goto J
bk:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	Fn9062(m, b+512, b+96)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto b
	}
	goto K
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bl
	}
	cY = 0
bm:
	x = cY
	goto aj
r:
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = base.I32_trunc_sat_f64_u(fE)
	cQ = *(*int32)(unsafe.Add(a, uint32(ag+a4)))
	if cQ != -1 {
		cX = cQ
		goto bn
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dS
	cR = b + 112
	aq = float64(0)
	fc = 0
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	fF = *(*float64)(unsafe.Add(a, uint32(cR)))
	ah = cS + base.I32_trunc_sat_f64_u(fF)
	fd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(cS+(fd-ai)+-4)))
	if aj < fc {
		j = aq
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if -1 < cT {
		a7 = cT
		goto L
	}
	dT = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	N = base.I32_wrap_i64(dT)
	if 83 <= N {
		goto bo
	}
	O = 1
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if -1 < a5 {
		goto bp
	}
	if aj < ai {
		j = aq
		goto h
	}
	ar = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aj-ai), base.F64_convert_i32_u(O)))
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto M
	}
	a6 = base.I32_trunc_sat_f64_s(ar)
bq:
	if a6 < 0 {
		j = aq
		goto h
	}
	a7 = a6
L:
	j = base.F64_convert_i32_u(a7)
h:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto N
	}
	cW = base.I32_trunc_sat_f64_s(j)
br:
	cX = cW
bn:
	if bm == 1 {
		df = o
		goto J
	}
	if base.I32_wrap_i64(bm) != 1 {
		goto bk
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dV
	goto K
ai:
	if L == 81 {
		goto bc
	}
	if L != 195 {
		goto s
	}
	goto r
bo:
	if !(85 <= uint32(N)) {
		O = 2
		goto n
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto n
	}
	if N == 90 {
		goto bs
	}
	cU = 8
bt:
	if N == 89 {
		goto bu
	}
	cV = cU
bv:
	O = cV
	goto n
bs:
	cU = 4
	goto bt
bu:
	cV = 2
	goto bv
M:
	fe = Fn10005(m, ar)
	a = m.M
	a6 = fe
	goto bq
bp:
	if a5*O+ai <= aj {
		a7 = a5
		goto L
	}
	j = aq
	goto h
N:
	ff = Fn10005(m, j)
	a = m.M
	cW = ff
	goto br
bl:
	cY = -1
	goto bm
u:
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dZ
	Fn9290(m, b+512, b+48, b+32)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	goto f
ak:
	if l&4398046511104 != 0 {
		c0 = b + 512
		*(*int64)(unsafe.Add(a, uint32(c0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	e = int64(uint64(l)>>43) & 255
	goto c
bj:
	bn = 195
	if dQ == bn {
		fm = int32(*(*uint8)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(base.F64_add(o, base.F64_convert_i32_u(a4))))+4)))
		f = base.F64_convert_i32_u(fm<<3 + 704)
		e = bn
		goto c
	}
	fn = 1
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	c1 = Fn10049(m, fo, 67)
	a = m.M
	c2 = ag + c1
	*(*int32)(unsafe.Add(a, uint32(c2))) = fn
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(o, o), base.F64_convert_i32_u(a4))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(c2)+4)) = uint16(fp)
	f = base.F64_convert_i32_u(c1)
	e = 67
	goto c
F:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bw
	}
	c3 = 0
bx:
	ak = c3
	goto bd
bw:
	c3 = -1
	goto bx
bf:
	if !(85 <= uint32(P)) {
		Q = 2
		goto m
	}
	if !(87 <= uint32(P)) {
		Q = 4
		goto m
	}
	if P == 90 {
		goto by
	}
	da = 8
bz:
	if P == 89 {
		goto bA
	}
	db = da
bB:
	Q = db
	goto m
by:
	da = 4
	goto bz
bA:
	db = 2
	goto bB
H:
	fs = Fn10005(m, at)
	a = m.M
	ba = fs
	goto bh
bg:
	if a9*Q+am <= an {
		bb = a9
		goto G
	}
	k = as
	goto g
I:
	ft = Fn10005(m, k)
	a = m.M
	dc = ft
	goto bi
}
func Fn9766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, aN, aO, h, e, aP, aQ, aR, aS, aT, aU, aV, N, u, aW int32
	var O, j, aX, aY, aZ, P, a0, a1, a2, Q, k, R, A, a3, a4, a5 int32
	var S, a6, a7, a8, a9, ba, bb, T, l, U, B, bc, bd, be, V, bf int32
	var bg, bh, bi, C, bj, W, v, bk, bl, bm, X, w, Y, Z, D, bn int32
	var bo, s, aa, ab, bp, bq, br, ac, ad, ae, af, ag, bs, ah, ai, bt int32
	var bu, aj, x, bv, bw, bx, ak, y, al, am, E, by, bz, t, an, ao int32
	var bA, bB, bC, ap, aq, ar, as, at, bD, au, av, bE int32
	var i, bF, bG, aw, ax, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, n, bZ, b0, b1, b2, ay, az, b3, aA int64
	var b4, b5, b6, b7, b8, o, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, aB, aC, cr, aD, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, aE, cD, cE, p, cF, F, aF, cG, cH int64
	var G, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var d, aG, dS, H, c, dT, dU, dV, f, dW, dX, aH, dY, I, dZ, d0 float64
	var d1, q, d2, d3, aI, J, aJ, K, z, g, d4, d5, d6, r, d7, d8 float64
	var aK, L, aL float64
	_, _, _ = aP, aQ, a2
	aM = m.G0
	b = aM - 2912
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+832)) < 131073 {
		goto m
	}
	Fn8678(m, b+832)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
m:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = base.B2i32(e == 72)
	aQ = base.B2i32(e&-129 != 67)
	d = float64(1)
F:
	if e == 72 {
		goto G
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bG
	Fn9872(m, b+2896, b+688)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = aG
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ax
	if aw != ax {
		goto H
	}
	if base.F64_lt(d, aG) != 0 {
		goto n
	}
o:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	m.G0 = b + 2912
	return
a:
	return
c:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	H = base.F64_add(d, float64(-1))
	if base.F64_ge(H, float64(0)) == 0 {
		z = H
		goto e
	}
	c = H
I:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = c
	a2 = base.B2i32(e != 72)
	if e != 72 {
		goto J
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto p
	}
	k = base.I32_trunc_sat_f64_u(c)
K:
	if 2147483646 < uint32(k) {
		goto q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto q
	}
	dT = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = base.I32_trunc_sat_f64_u(dT)
	A = h + R
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(a3) <= uint32(k) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(a4) <= uint32(k) {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = *(*int64)(unsafe.Add(a, uint32(h+a5+k<<3)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = o
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cr
	if base.I32_wrap_i64(aC) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(R)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	cs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	Fn9424(m, b+2896, b+432, k)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
M:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
h:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if cx != 1 {
		goto r
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if cy != 1 {
		goto r
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+784))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_gt(dU, dV) != 0 {
		goto s
	}
	z = c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	g = base.F64_add(z, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = g
	if e == 72 {
		goto N
	}
	if e == 81 {
		goto O
	}
	if e != 0 {
		goto P
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_u(d)
R:
	if 2147483646 < uint32(j) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aX) <= uint32(j) {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aY) <= uint32(j) {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = *(*int64)(unsafe.Add(a, uint32(h+aZ+j<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = n
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = az
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	if base.I32_wrap_i64(az) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(N)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aA
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b4
	Fn9424(m, b+768, b+544, j)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
T:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b6
	goto c
G:
	dS = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(dS)
	u = h + N
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(d, base.F64_convert_i32_u(aW)) != 0 {
		goto Q
	}
	goto o
n:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d
	if e&-129 != 67 {
		goto U
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	Fn9060(m, b+2896, b+608, b+592)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	goto c
H:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bK
	aS = Fn10149(m, b+672, b+656)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != -1 {
		goto o
	}
	goto n
U:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bU
	Fn9878(m, b+2896, b+640, b+624)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bW
	goto c
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto V
	}
	O = 0
W:
	j = O
	goto R
V:
	O = -1
	goto W
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ay
	goto j
u:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b2
	Fn9878(m, b+784, b+576, b+560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
S:
	if n&4398046511104 != 0 {
		P = b + 2896
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
X:
	z = K
	goto e
f:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aB
	goto g
J:
	if e&-129 != 67 {
		goto Y
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	Fn9060(m, b+2896, b+496, b+480)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	goto h
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto Z
	}
	Q = 0
aa:
	k = Q
	goto K
Z:
	Q = -1
	goto aa
q:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cc
	Fn9878(m, b+2896, b+464, b+448)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ce
	goto h
L:
	if o&4398046511104 != 0 {
		S = b + 2896
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto g
Y:
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = co
	Fn9878(m, b+2896, b+528, b+512)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cq
	goto h
s:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = c
	f = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = f
	if e != 72 {
		goto ab
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto v
	}
	l = base.I32_trunc_sat_f64_u(c)
ac:
	if 2147483646 < uint32(l) {
		goto w
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto w
	}
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(dW)
	B = h + U
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bc) <= uint32(l) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bd) <= uint32(l) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = *(*int64)(unsafe.Add(a, uint32(h+be+l<<3)))
	if p == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto ad
	}
	G = 1
	I = base.F64_reinterpret_i64(p)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = I
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if C == 72 {
		goto ae
	}
	if C == 81 {
		goto af
	}
	if C != 0 {
		goto ag
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cC
	ba = Fn10149(m, b+416, b+400)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 1 {
		z = c
		goto e
	}
	goto s
ab:
	if e&-129 != 67 {
		goto ah
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cP
	Fn9060(m, b+2896, b+352, b+336)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cR
	goto k
v:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ai
	}
	T = 0
aj:
	l = T
	goto ac
ai:
	T = -1
	goto aj
w:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	Fn9878(m, b+752, b+320, b+304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto k
d:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(U)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	Fn9424(m, b+2896, b+288, l)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	G = cH
	I = dY
	goto x
ad:
	if p&4398046511104 == 0 {
		goto ak
	}
	V = b + 2896
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	F = cF
	aH = dX
al:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		I = aH
		goto x
	}
	goto d
ak:
	F = int64(uint64(p)>>43) & 255
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto al
ah:
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	Fn9878(m, b+2896, b+384, b+368)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cX
	goto k
b:
	K = base.F64_add(c, float64(-1))
	if base.F64_ge(K, float64(0)) != 0 {
		c = K
		goto I
	}
	goto X
ag:
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dk
	Fn9292(m, b+2896, b+176, b+160, b+144)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
af:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if c6 != 1 {
		goto am
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = d0
an:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto y
	}
	w = base.I32_trunc_sat_f64_u(f)
ao:
	if base.F64_ne(f, base.F64_convert_i32_u(w)) != 0 {
		goto b
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Y = h + base.I32_trunc_sat_f64_u(d2)
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != -1 {
		ag = Z
		goto ap
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
	D = b + 256
	bn = 0
	bo = m.G0
	s = bo - 16
	m.G0 = s
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = *(*float64)(unsafe.Add(a, uint32(D)))
	ab = aa + base.I32_trunc_sat_f64_u(d3)
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bp-bq+aa)))
	if br&2147483647 == 2147483646 {
		af = bn
		goto aq
	}
	dd = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(s))) = de
	ac = Fn9061(m, s)
	a = m.M
	ad = 0
	if ad < ac {
		goto ar
	}
	ae = ad
as:
	af = ae
aq:
	m.G0 = s + 16
	ag = af
ap:
	if uint32(ag) <= uint32(w) {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
au:
	*(*uint8)(unsafe.Add(a, uint32(h+bs+w)+4)) = uint8(ai)
	goto b
ae:
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto z
	}
	v = base.I32_trunc_sat_f64_u(f)
av:
	if 2147483646 < uint32(v) {
		goto A
	}
	if base.F64_ne(f, base.F64_convert_i32_u(v)) != 0 {
		goto A
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	Fn10112(m, base.I32_trunc_sat_f64_u(dZ), v, b+192)
	a = m.M
	goto b
z:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aw
	}
	W = 0
ax:
	v = W
	goto av
aw:
	W = -1
	goto ax
A:
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	Fn9292(m, b+2896, b+240, b+224, b+208)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
am:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bl != 1 {
		goto ay
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c8
az:
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	q = d1
	goto an
ay:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = da
	Fn9062(m, b+2896, b+272)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto az
y:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aA
	}
	X = 0
aB:
	w = X
	goto ao
aA:
	X = -1
	goto aB
ar:
	ae = ac
	goto as
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		ah = 0
		goto aC
	}
	aI = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), aI)), q)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aD
	}
	aJ = J
aE:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aJ))
aC:
	ai = ah
	goto au
aD:
	aJ = base.F64_add(J, aI)
	goto aE
l:
	d = base.F64_add(d, float64(1))
	goto F
P:
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
	Fn9292(m, b+2896, b+32, b+16, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dR
	goto l
O:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if dz != 1 {
		goto aF
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	r = d5
aG:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto B
	}
	y = base.I32_trunc_sat_f64_u(g)
aH:
	if base.F64_ne(g, base.F64_convert_i32_u(y)) != 0 {
		goto C
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = h + base.I32_trunc_sat_f64_u(d7)
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != -1 {
		at = am
		goto aI
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dF
	E = b + 112
	by = 0
	bz = m.G0
	t = bz - 16
	m.G0 = t
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*float64)(unsafe.Add(a, uint32(E)))
	ao = an + base.I32_trunc_sat_f64_u(d8)
	bA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(bA-bB+an)))
	if bC&2147483647 == 2147483646 {
		as = by
		goto aJ
	}
	dG = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dH
	ap = Fn9061(m, t)
	a = m.M
	aq = 0
	if aq < ap {
		goto aK
	}
	ar = aq
aL:
	as = ar
aJ:
	m.G0 = t + 16
	at = as
aI:
	if uint32(at) <= uint32(y) {
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aN:
	*(*uint8)(unsafe.Add(a, uint32(h+bD+y)+4)) = uint8(av)
C:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	goto l
N:
	d4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto D
	}
	x = base.I32_trunc_sat_f64_u(g)
aO:
	if 2147483646 < uint32(x) {
		goto E
	}
	if base.F64_ne(g, base.F64_convert_i32_u(x)) != 0 {
		goto E
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	Fn10112(m, base.I32_trunc_sat_f64_u(d4), x, b+48)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = do
aP:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dy
	goto l
D:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aQ
	}
	aj = 0
aR:
	x = aj
	goto aO
aQ:
	aj = -1
	goto aR
E:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	Fn9292(m, b+2896, b+96, b+80, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dw
	goto aP
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if bw != 1 {
		goto aS
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dB
aT:
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	r = d6
	goto aG
aS:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	Fn9062(m, b+2896, b+128)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto aT
B:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aU
	}
	ak = 0
aV:
	y = ak
	goto aH
aU:
	ak = -1
	goto aV
aK:
	ar = ap
	goto aL
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		au = 0
		goto aW
	}
	aK = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), aK)), r)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aX
	}
	aL = L
aY:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
aW:
	av = au
	goto aN
aX:
	aL = base.F64_add(L, aK)
	goto aY
}
