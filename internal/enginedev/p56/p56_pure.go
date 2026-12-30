package p56

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p55"
	"math"
	"unsafe"
)

func Fn326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, e, l, D, aR, aS, aT, aU, aV int32
	var aW, t, aX, aY, n, E, aZ, o, a0, a1, a2, a3, a4, a5, F, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, k, u, bk int32
	var d, G, bl, H, v, bm, bn, bo, bp, bq, br, bs, I, bt, bu, bv int32
	var J, bw, w, K, L, bx, by, x, y, z, bz, bA, bB int32
	var c, bC, bD, N, bE, bF, bG, bH, O, bI, bJ, bK, p, A, bL, bM int64
	var bN, bO, bP, P, bQ, bR, bS, bT, bU, bV, Q, R, S, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, T, b5, b6, b7, b8, b9, ca, U, cb, V int64
	var W, X, cc, cd, ce, cf, cg, ch, ci, cj, ck, Y, cl, cm, cn, co int64
	var cp, Z, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, aa, ab, h, j, ac, ad, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, ae, af, cX, cY, cZ, c0, c1 int64
	var c2, ag, c3, ah, i, ai, aj, ak, al, c4, c5, c6, c7, c8, c9, am int64
	var an, da, db, ao, ap, aq, ar, as, B, at, au, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, f, av, aw, do, dp int64
	var ax, ay, dq, dr, ds, dt, az, aA, aB, aC, aD, du, q, r, aE, C float64
	var aF, s, aG, dv, dw, dx, dy, aH, dz, dA, dB, dC, dD, dE, dF, dG float64
	var dH, dI, dJ, aI, aJ, g, dK float64
	aK = m.G0
	b = aK - 3520
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+1456)) < 131073 {
		goto f
	}
	Fn1427(m, b+1456)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	c = 0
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
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bD
	Fn283(m, b+3504, b+984)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(N+-1) {
		goto s
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto g
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	av = 4681398354163269632
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	Fn1509(m, b+1216, b+72, b+56, b+40, b+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	Fn3692(m, b+8)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bH
	Fn320(m, b+3504, l1, b+952)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = O
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aQ + l1
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bI
	dq = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dq
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bJ
	dr = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dr
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bK
	ds = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ds
	dt = *(*float64)(unsafe.Add(a, uint32(l5)))
	l = base.I32_trunc_sat_f64_u(dt)
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if p == 7 {
		goto t
	}
	D = base.B2i32(l != 0)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u((base.B2i32(p != 0) | D) & 1)
v:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = A
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bL
	if 1 < uint64(A+-1) {
		goto w
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto i
	}
b:
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	j = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = j
	ac = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ad
	dF = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dF
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cT
	Fn1180(m, l5, l1, b+504, b+488, b+472, b+456, b+440, b+424, b+408, b+392, b+376, b+360, b+344, b+328)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1280)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cU
	dG = *(*float64)(unsafe.Add(a, uint32(e)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dG
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cW
	Fn3806(m, b+3504, b+312, 91560, 1467512)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = af
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	Fn2466(m, b+3504, b+296, b+280, b+264)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c2
	Fn317(m, b+3504, l1, b+248)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dH
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c3
	k = b + 1008
	u = b + 232
	bk = m.G0
	d = bk - 48
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if G == 6 {
		goto x
	}
	if G != 33 {
		goto y
	}
	bl = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, uint32(u)))
	v = H + base.I32_trunc_sat_f64_u(dI)
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if bm == bl {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bn != 0 {
		goto A
	}
z:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
c:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	Fn1891(m, k, d)
	a = m.M
j:
	m.G0 = d + 48
	al = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(al+-1) {
		goto B
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto k
	}
l:
	Fn3694(m, 42, 86776)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if N == 0 {
		goto h
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bF
	aO = Fn3680(m, b+968)
	a = m.M
	if aO == 0 {
		goto h
	}
	goto g
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	if l != 0 {
		goto C
	}
	az = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = az
	if l == 0 {
		goto v
	}
	D = 1
	goto u
C:
	az = float64(1)
	goto D
i:
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bP
	Fn3806(m, b+1328, b+920, 204008, 1461896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(P+-1) {
		goto E
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto m
	}
n:
	t = base.I32_wrap_i64(p)
	if t != 33 {
		goto F
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b0
	Fn1896(m, b+1120, b+808)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b2
	aX = Fn3786(m, b+792, 26712, 6)
	a = m.M
	q = base.F64_convert_i32_s(aX)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = q
	if base.F64_eq(q, float64(0)) != 0 {
		r = q
		goto H
	}
	r = base.F64_convert_i32_u(base.B2i32(p != 7) | base.B2i32(l != 0))
H:
	aE = float64(0)
	if base.F64_gt(r, aE)|base.F64_lt(r, aE) != 1 {
		s = r
		goto I
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	Fn3806(m, b+1280, b+776, 86176, 1462112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(e)+1672))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1680)))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = base.I64_extend_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = C
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	T = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if T != 1 {
		goto J
	}
	o = base.B2i32(n == 1) & base.F64_eq(aF, C)
d:
	s = base.F64_convert_i32_s(o)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = s
	aG = float64(0)
	if base.F64_gt(s, aG)|base.F64_lt(s, aG) != 1 {
		goto K
	}
	b9 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	Fn3806(m, b+3504, b+728, 84560, 1462184)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dv
	U = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cb
	Fn3806(m, b+3504, b+712, 84576, 1462256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dw
	V = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = V
	W = 4686254072389435392
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = V
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ce
	Fn2464(m, b+3504, b+696, b+680, b+664)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cg
K:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ci
L:
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ck
	Fn3806(m, b+3504, b+648, 204312, 1462328)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cl
	if base.I32_wrap_i64(Y) != 2 {
		goto o
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(dx) != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4607182418800017408
o:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	Fn3806(m, b+3504, b+632, 174472, 1462400)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if a5 == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = 4607182418800017408
N:
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	Fn3806(m, b+3504, b+616, 174472, 1462472)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dz
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Z
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cq
O:
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	Fn3806(m, b+3504, b+600, 147136, 1462544)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if a8 != 0 {
		goto P
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto Q
	}
P:
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	Fn3806(m, b+3504, b+584, 147136, 1462616)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cv
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dB
Q:
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	Fn3806(m, b+3504, b+568, 177832, 1462688)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if bb != 0 {
		goto R
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if base.I32_trunc_sat_f64_u(dC) == 0 {
		goto S
	}
R:
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	Fn3806(m, b+3504, b+552, 177832, 1462760)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cA
	dD = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dD
S:
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cC
	Fn3806(m, b+3504, b+536, 176872, 1462832)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if be != 0 {
		goto T
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto b
	}
T:
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cE
	Fn3806(m, b+1232, b+520, 176872, 1462904)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cG
	goto b
w:
	if A == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bN
	aR = Fn3680(m, b+936)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto i
m:
	bS = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bT
	Fn3806(m, b+1296, b+888, 84560, 1461968)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bV
	Fn3806(m, b+3504, b+872, 85584, 1462040)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = du
	Q = 4686250224098738176
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = S
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bY
	Fn2464(m, b+1312, b+856, b+840, b+824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto L
E:
	if P == 0 {
		goto n
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bR
	aT = Fn3680(m, b+904)
	a = m.M
	if aT == 0 {
		goto n
	}
	goto m
F:
	q = base.F64_convert_i32_u(base.B2i32(2 < uint32(t&-5)) & base.B2i32(t&-129 != 67))
	goto G
J:
	E = base.I32_wrap_i64(T)
	if E&-129 != 67 {
		goto U
	}
	if n&127 == 67 {
		b5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
		*(*int64)(unsafe.Add(a, uint32(b)+760)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
		*(*int64)(unsafe.Add(a, uint32(b)+752)) = b8
		aZ = Fn3787(m, b+760, b+744)
		a = m.M
		o = aZ
		goto d
	}
U:
	if E != n {
		o = 0
		goto d
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(aF) == base.I32_trunc_sat_f64_u(C))
	goto d
M:
	dy = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	F = base.I32_trunc_sat_f64_u(dy)
	if F != 0 {
		goto V
	}
	aH = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aH
	if F == 0 {
		goto O
	}
	goto N
V:
	aH = float64(1)
	goto W
x:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = *(*float64)(unsafe.Add(a, uint32(u)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(dJ))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(br)>>4) & 1)
	goto j
y:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto j
A:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(H+bo)))
	if i == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn3675(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
k:
	I = b + 3504
	Fn1511(m, I, 2)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c9
	Fn3806(m, I, b+200, 376, 1467872)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = an
	da = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn1786(m, b+3504, b+184, b+168)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto e
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto X
	}
	aq = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aq) {
		goto Y
	}
	ar = aq
Z:
	B = ar
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn2513(m, b+3504, b+152, b+136, b+120, 1, b+1000)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = df
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by == 0 {
		goto aa
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dj
	x = b + 104
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto q
	}
	if y&2147483519 == 67 {
		goto q
	}
	dK = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dK) != 0) != 0 {
		z = x
		goto ab
	}
q:
	z = b + 88
ab:
	dk = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
ac:
	m.G0 = b + 3520
	return
B:
	if al == 0 {
		goto l
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	bs = Fn3680(m, b+216)
	a = m.M
	if bs == 0 {
		goto l
	}
	goto k
e:
	B = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
X:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
ad:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	L = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ae:
	B = base.I64_extend_i32_u(L) | -2212217395085312
	goto p
Y:
	ar = 9221120237041090560
	goto Z
r:
	bv = 0
	J = Fn3674(m, bv, 4)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	w = J + bw
	as = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(g, float64(0))
	if uint64(as) < 4294967296 {
		goto af
	}
	K = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	L = J
	goto ae
af:
	K = 1
	goto ag
aa:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto ac
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aZ, a, a0, a1, a2, a3, a4, a5, a6, v, I, a7, a8, a9, J, K int32
	var C, w, ba, bb, bc, bd, p, be, L, x, N, bf, bg, bh, O, P int32
	var D, y, bi, bj, bk, t, z, Q, bl, bm, bn, bo, bp, bq, br, A int32
	var q, bs, bt, bu, bv, bw, bx, by, R, bz, S, bA, bB, T, bC, bD int32
	var bE, U, V, W, X, bF, bG, bH, Y, Z, aa, bI, bJ, bK, bL, ab int32
	var bM, ac, bN, bO, bP, bQ, bR, ad, bS, ae, bT, bU, bV, bW, bX, bY int32
	var bZ int32
	var c, b0, b1, af, b2, b3, ag, b4, b5, b6, b7, b8, b9, ah, ca, cb int64
	var ai, aj, k, g, cc, cd, ak, ce, cf, cg, ch, ci, cj, ck, E, cl int64
	var cm, al, am, cn, co, cp, cq, cr, cs, an, ct, cu, cv, cw, ao, ap int64
	var cx, cy, cz, cA, cB, cC, l, n, cD, cE, aq, cF, cG, cH, cI, ar int64
	var F, cJ, cK, as, cL, cM, at, au, cN, cO, cP, av, h, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, aw, ax, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, ay, B, dc, dd, de, az, aA, df, dg, aB, dh int64
	var di, dj, aC, dk, dl, dm, dn, do, aD, i, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, aE, j, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, aF, d, aG, aH, dP, dQ, e, aI, aJ, dR int64
	var dS int64
	var aK, aL, aM, aN, aO, f, aP, aQ, dT, aR, dU, o, aS, aT, aU, dV float64
	var u, dW, r, aV, G, aW, dX, s, aX, H, aY float64
	_, _ = bs, bt
	aZ = m.G0
	a = aZ - 3728
	m.G0 = a
	if 33030144 <= uint32(a+1664) {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a0-(a+1664)) < 131073 {
		goto h
	}
	Fn1427(m, a+1664)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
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
	b0 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = b1
	Fn3806(m, a+3712, a+1152, 5712, 1247408)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = af
	aK = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = aK
	if base.I32_wrap_i64(af) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto i
	}
d:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b3
	Fn759(m, a+1488, l1, a+1136)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(ag+-1) {
		goto s
	}
	aL = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto j
	}
k:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b9
	Fn3806(m, a+3712, a+1104, 5712, 1247912)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ah
	aN = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = aN
	if base.I32_wrap_i64(ah) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aN) != 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = 0
	ca = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cb
	Fn3806(m, a+3712, a+1088, 5712, 1247984)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ai
	aO = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = aO
	v = *(*int32)(unsafe.Add(b, _consts[1]))
	if base.I32_wrap_i64(ai) != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(aO) == 0 {
		goto e
	}
t:
	I = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	aj = 7
	k = aj
	f = float64(0)
	g = aj
l:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cd
	Fn507(m, a+3712, a+1072)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if 1 < uint64(ak+-1) {
		goto u
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto m
	}
	l = k
	o = f
	n = g
b:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cE
	Fn508(m, a+3712, a+832)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if 1 < uint64(aq+-1) {
		goto v
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto f
	}
e:
	F = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if F == 0 {
		goto n
	}
	if F != 7 {
		goto w
	}
	dV = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.I32_trunc_sat_f64_u(dV) == 0 {
		goto n
	}
w:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cK
	Fn3806(m, a+3712, a+784, 86328, 1248272)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	as = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if as != 1 {
		goto x
	}
	if base.F64_eq(u, float64(27)) != 0 {
		goto o
	}
	if base.F64_eq(u, float64(5)) != 0 {
		goto p
	}
	if base.F64_eq(u, float64(3)) != 0 {
		goto c
	}
	if base.F64_eq(u, float64(4)) != 0 {
		goto c
	}
q:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	aI = 4684849996040765440
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = e
	Fn1509(m, a+1232, a+768, a+752, a+736, a+720)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dS
	Fn3692(m, a+704)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = b7
	goto i
s:
	if ag == 0 {
		goto k
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b5
	a4 = Fn3680(m, a+1120)
	b = m.M
	if a4 == 0 {
		goto k
	}
	goto j
m:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ch
	Fn3806(m, a+3712, a+1040, 147208, 1248056)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ci
	dT = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = dT
	if g != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto r
	}
	J = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
	K = int32(*(*uint16)(unsafe.Add(b, uint32(J<<1)+uint32(_consts[17]))))
	C = J * 12
	w = *(*int32)(unsafe.Add(b, uint32(C)+uint32(_consts[18])))
	ba = *(*int32)(unsafe.Add(b, uint32(C)+uint32(_consts[19])))
	if uint32(ba) <= uint32(w) {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(C)+uint32(_consts[18]))) = w + K
	bb = *(*int32)(unsafe.Add(b, _consts[20]))
	bc = 72
	*(*uint8)(unsafe.Add(b, uint32(bb+int32(uint32(w)>>4)))) = uint8(bc)
	p = w
z:
	be = 0
	L = *(*int32)(unsafe.Add(b, _consts[1]))
	x = L + p
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = be
	*(*int32)(unsafe.Add(b, uint32(x)+8)) = 4
	N = p + 16
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(b, uint32(x))) = 0
	base.MemoryFill(m, L+N, int32(0), int32(32))
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ck
	Fn3768(m, p, 0, a+848)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(v+p))) = 1
	E = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = E
	aR = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = aR
	l = E
	o = aR
	n = E
	goto b
u:
	if ak == 0 {
		l = k
		o = f
		n = g
		goto b
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cf
	a8 = Fn3680(m, a+1056)
	b = m.M
	if a8 == 0 {
		l = k
		o = f
		n = g
		goto b
	}
	goto m
r:
	if k != 72 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(b, uint32(v+base.I32_trunc_sat_f64_u(f))+12))
	if bf == 0 {
		goto B
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cm
	Fn3806(m, a+1568, a+960, 88560, 1248128)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = al
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cq
	Fn2464(m, a+3712, a+944, a+928, a+912)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
C:
	dU = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cw
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = dU
	l = 72
	o = f
	n = g
	goto b
y:
	bd = Fn3696(m, K, 72)
	b = m.M
	p = bd
	goto z
A:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ao
	Fn3806(m, a+1504, a+1024, 88560, 1680200)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cC
	Fn2464(m, a+1584, a+1008, a+992, a+976)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	l = k
	o = f
	n = g
	goto b
B:
	O = 72
	P = int32(*(*uint16)(unsafe.Add(b, uint32(I<<1)+uint32(_consts[17]))))
	D = I * 12
	y = *(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[18])))
	bi = *(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[19])))
	if uint32(bi) <= uint32(y) {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(D)+uint32(_consts[18]))) = y + P
	bj = *(*int32)(unsafe.Add(b, _consts[20]))
	*(*uint8)(unsafe.Add(b, uint32(bj+int32(uint32(y)>>4)))) = uint8(O)
	t = y
E:
	z = v + t
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = t + 16
	Q = 0
	*(*int32)(unsafe.Add(b, uint32(z))) = Q
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cs
	Fn3768(m, t, Q, a+896)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(z))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(t)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = an
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cv
	Fn1774(m, a+3712, a+880, a+864)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto C
D:
	bk = Fn3696(m, P, O)
	b = m.M
	t = bk
	goto E
f:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cI
	Fn3806(m, a+3712, a+800, 5712, 1248200)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ar
	aU = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = aU
	if base.I32_wrap_i64(ar) != 7 {
		k = l
		f = o
		g = n
		goto l
	}
	if base.I32_trunc_sat_f64_u(aU) != 0 {
		k = l
		f = o
		g = n
		goto l
	}
	goto e
v:
	if aq == 0 {
		goto f
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cG
	bp = Fn3680(m, a+816)
	b = m.M
	if bp != 0 {
		goto e
	}
	goto f
F:
	Fn3694(m, 42, 85048)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = d
	aG = 4684357414831521792
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	Fn1509(m, a+1456, a+64, a+48, a+32, a+16)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a))) = dQ
	Fn3692(m, a)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bU = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if bU == 0 {
		goto G
	}
	dN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dO
H:
	m.G0 = a + 3728
	return
o:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dz
	Fn3806(m, a+3712, a+208, 147208, 1248344)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dD
	Fn760(m, a+1616, l1, a+192)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(b, _consts[21]))
	ad = Fn3674(m, bQ, 6)
	b = m.M
	bS = *(*int32)(unsafe.Add(b, _consts[1]))
	ae = ad + bS
	*(*int32)(unsafe.Add(b, uint32(ae)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(ae))) = bR + 777
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(ad)
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aE
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dM
	Fn762(m, a+3712, a+176, l1, a+160, a+144, a+128, a+112, a+96, a+80)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
p:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c0
	Fn3806(m, a+3712, a+528, 147208, 1252016)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aw
	T = base.I32_wrap_i64(F)
	if T != 9 {
		goto I
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c2
	Fn1996(m, a+3712, a+496)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c4
J:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if c9 == 1 {
		U = a + 1584
		goto K
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = db
	Fn1523(m, a+3712, a+480)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	U = a + 3712
K:
	r = *(*float64)(unsafe.Add(b, uint32(U)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto L
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
M:
	if W&32 == 0 {
		goto N
	}
	X = v + l1
	ay = int64(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[22]))))
	dX = *(*float64)(unsafe.Add(b, uint32(X)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = dX
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = B
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = de
	Fn2464(m, a+3712, a+464, a+448, a+432)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if T == 0 {
		goto F
	}
	az = 4676900252094038016
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aA
	df = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aA
	Fn1777(m, a+3712, a+416, a+400, -1554927784)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aB
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dh
	if aB == 1 {
		Y = a + 1504
		goto O
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dj
	Fn1523(m, a+3712, a+384)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Y = a + 3712
O:
	s = *(*float64)(unsafe.Add(b, uint32(Y)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
Q:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_s(aa & -33)
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aC
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aC
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dm
	Fn1559(m, a+1552, a+368, 48512, a+352, 1252160, 1)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
N:
	dn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = do
	Fn760(m, a+1648, l1, a+336)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(b, _consts[21]))
	ab = Fn3674(m, bK, 6)
	b = m.M
	bM = *(*int32)(unsafe.Add(b, _consts[1]))
	ac = ab + bM
	*(*int32)(unsafe.Add(b, uint32(ac)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(ac))) = bL + 777
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(ab)
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aD
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dx
	Fn762(m, a+3712, a+320, l1, a+304, a+288, a+272, a+256, a+240, a+224)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto g
c:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cM
	Fn3806(m, a+3712, a+688, 147208, 1252232)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = at
	Fn3806(m, a+3712, a+672, 96992, 1252304)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cN
	dW = *(*float64)(unsafe.Add(b, uint32(a)+3712))
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = dW
	cO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cP
	Fn760(m, a+1616, l1, a+656)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 0
	by = *(*int32)(unsafe.Add(b, _consts[21]))
	R = Fn3674(m, bx, 6)
	b = m.M
	bz = *(*int32)(unsafe.Add(b, _consts[1]))
	S = R + bz
	*(*int32)(unsafe.Add(b, uint32(S)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(S))) = by + 776
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(R)
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = av
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = h
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cY
	Fn761(m, a+3712, a+640, l1, a+624, a+608, a+592, a+576, a+560, a+544)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto g
x:
	A = base.I32_trunc_sat_f64_u(u)
	q = base.I32_wrap_i64(as)
	bs = base.B2i32(q != 1)
	if q != 1 {
		goto R
	}
	if A == 27 {
		goto o
	}
R:
	if q != 1 {
		goto S
	}
	if A == 5 {
		goto p
	}
S:
	bt = base.B2i32(q != 1)
	if q != 1 {
		goto T
	}
	if A == 3 {
		goto c
	}
T:
	if q != 1 {
		goto q
	}
	if A != 4 {
		goto q
	}
	goto c
I:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c6
	Fn3806(m, a+3712, a+512, 48512, 1252088)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c8
	goto J
L:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		V = 0
		goto U
	}
	aV = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), aV)), r)
	if base.F64_lt(G, float64(0)) != 0 {
		goto V
	}
	aW = G
W:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
U:
	W = V
	goto M
V:
	aW = base.F64_add(G, aV)
	goto W
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		Z = 0
		goto X
	}
	aX = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), aX)), s)
	if base.F64_lt(H, float64(0)) != 0 {
		goto Y
	}
	aY = H
Z:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
X:
	aa = Z
	goto Q
Y:
	aY = base.F64_add(H, aX)
	goto Z
G:
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(b, uint32(l0))) = aF
	goto H
}
func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cf, b, cg, ch, ac, d, w, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ad, ae, ct, af, cu, x, ag, ah, cv, ai, cw, y, aj, ak int32
	var cx, al, cy, z, am, an, cz, ao, cA, A, ap, aq, cB, ar, cC, B int32
	var as, at, cD, cE, cF, au, av, cG, aw, cH, C, ax, ay, cI, az, cJ int32
	var D, aA, aB, cK, aC, cL, E, aD, aE, cM, aF, cN, F, aG, aH, cO int32
	var aI, cP, G, aJ, aK, cQ, cR, aL, aM, aN, H, v, cS, cT, cU, t int32
	var u, aO, cV, cW, cX, cY, aP, aQ, cZ, aR, c0, I, aS, aT, c1, aU int32
	var c2, J, aV, aW, c3, aX, c4, K, aY, aZ, c5, a0, c6, L, a1, a2 int32
	var c7 int32
	var c, c8, c9, da, db, dc, dd, de, df, a3, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, a4, du, dv, a5, a6, dw, dx, dy int64
	var a7, a8, a9, ba, bb, bc, N, bd, be, bf, bg, bh, O, bi, bj, bk int64
	var bl, bm, P, bn, bo, bp, Q, bq, br, bs, R, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, bt, bu, bv, bw, bx, by, S, bz, bA, bB int64
	var bC, bD, T, bE, bF, bG, bH, bI, U, bJ, bK, bL, V, bM, bN, bO int64
	var W, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, bQ, bR, eg, eh, bS, bT, bU, bV, bW, bX, X, bY, bZ, b0 int64
	var b1, b2, Y, b3, b4, b5, Z, b6, b7, b8, aa, ei, ej, ek, el, em int64
	var en, b9 int64
	var ab, ca, eo, ep, cb, cc, cd, ce, eq, e, f, g, h, i, er, j float64
	var k, l, n, o, es, et, eu, p, q, r, s float64
	cf = m.G0
	b = cf - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg-(b+960)) < 131073 {
		goto k
	}
	Fn1427(m, b+960)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
k:
	c = 0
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
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	d = ac + l1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	ab = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = base.I64_extend_i32_u(w) & 255
	if 1 < uint32((w+-1)&255) {
		goto U
	}
	ca = float64(0)
	if base.F64_gt(ab, ca)|base.F64_lt(ab, ca) == 1 {
		goto l
	}
b:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	m.G0 = b + 3024
	return
a:
	return
l:
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if da != 1 {
		goto m
	}
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db != 1 {
		goto m
	}
	eo = *(*float64)(unsafe.Add(a, uint32(l3)))
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(eo, ep) == 0 {
		goto n
	}
	goto b
U:
	if w&255 == 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c9
	ci = Fn3680(m, b+544)
	a = m.M
	if ci == 0 {
		goto b
	}
	goto l
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(a3+-1) {
		goto V
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l5)))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto o
	}
p:
	ee = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	Fn3806(m, b+944, b+64, 84560, 1473272)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn3806(m, b+912, b+48, 135360, 1473344)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	eg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eh
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = -536561674178664
	p = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	q = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto c
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto W
	}
	bV = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(bV) {
		goto X
	}
	bW = bV
Y:
	X = bW
q:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bZ = bY + -1
	if 3 < uint64(bZ) {
		goto d
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Z
	}
	b0 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b0) {
		goto aa
	}
	b1 = b0
ab:
	Y = b1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Y
	switch aP + -1 {
	case 0:
		goto ac
	default:
	case 3:
		goto ad
	}
ae:
	Z = base.I64_extend_i32_u(aP)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
s:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	switch aQ + -1 {
	case 0:
		goto af
	default:
	case 3:
		goto ag
	}
ah:
	aa = base.I64_extend_i32_u(aQ)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
t:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = -536561674270112
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	ei = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn2513(m, b+3008, b+32, b+16, b, 6, b+560)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
m:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = df
	cj = Fn3800(m, b+528, b+512)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj < 1 {
		goto b
	}
	goto n
o:
	di = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dl
	Fn3806(m, b+928, b+480, 145608, 1472840)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dp
	Fn3806(m, b+896, b+464, 84560, 1472912)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dr
	Fn3806(m, b+880, b+448, 135360, 1472984)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cp != 6 {
		goto ai
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dt
	Fn1927(m, b+784, b+352)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(a4+-1) {
		goto aj
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto u
	}
v:
	dQ = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dQ
	dR = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dR
	Fn3806(m, b+848, b+240, 84560, 1473200)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dS
	es = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = es
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dT
	et = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = et
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aM = 72
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[17]))))
	H = aL * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	if uint32(cS) <= uint32(v) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18]))) = v + aN
	cT = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(v)>>4)))) = uint8(aM)
	t = v
al:
	u = ac + t
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -536561674178664
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dV
	Fn3768(m, t, aO, b+224)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	Fn3768(m, t, 2, b+208)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dZ
	Fn3768(m, t, 3, b+192)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d1
	Fn3768(m, t, 4, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 6
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = -536561674270112
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = base.F64_convert_i32_u(t)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	Fn1776(m, b+3008, b+160, b+144, b+128)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
am:
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eu
an:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	Fn2464(m, b+3008, b+112, b+96, b+80)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
V:
	if a3 == 0 {
		goto p
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dh
	cl = Fn3680(m, b+496)
	a = m.M
	if cl == 0 {
		goto p
	}
	goto o
ai:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dG
	Fn3806(m, b+3008, b+432, 86128, 1693088)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dH
	er = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = er
	dI = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dJ
	Fn3806(m, b+3008, b+416, 84560, 1693160)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	j = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	k = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	l = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto e
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ao
	}
	bw = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bw) {
		goto ap
	}
	bx = bw
aq:
	S = bx
w:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = -536561674178664
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto f
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ar
	}
	bB = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bB) {
		goto as
	}
	bC = bB
at:
	T = bC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto g
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto au
	}
	bG = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bG) {
		goto av
	}
	bH = bG
aw:
	U = bH
y:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	switch av + -1 {
	case 0:
		goto ax
	default:
	case 3:
		goto ay
	}
az:
	V = base.I64_extend_i32_u(av)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
z:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	switch au + -1 {
	case 0:
		goto aA
	default:
	case 3:
		goto aB
	}
aC:
	W = base.I64_extend_i32_u(au)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
A:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = -536561674270112
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	dK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dP
	Fn2513(m, b+864, b+400, b+384, b+368, 7, b+624)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto an
u:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	Fn3806(m, b+3008, b+320, 86128, 1473056)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eq
	dx = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dx
	dy = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dy
	Fn3806(m, b+3008, b+304, 84560, 1473128)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	e = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	f = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	g = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto h
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aD
	}
	ba = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ba) {
		goto aE
	}
	bb = ba
aF:
	N = bb
B:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = -536561674178664
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = bd + -1
	if 3 < uint64(be) {
		goto i
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aG
	}
	bf = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bf) {
		goto aH
	}
	bg = bf
aI:
	O = bg
C:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto j
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aJ
	}
	bk = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bk) {
		goto aK
	}
	bl = bk
aL:
	P = bl
D:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	switch ad + -1 {
	case 0:
		goto aM
	default:
	case 3:
		goto aN
	}
aO:
	Q = base.I64_extend_i32_u(ad)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	switch ae + -1 {
	case 0:
		goto aP
	default:
	case 3:
		goto aQ
	}
aR:
	R = base.I64_extend_i32_u(ae)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = -536561674270112
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	dz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	Fn2513(m, b+3008, b+288, b+272, b+256, 7, b+712)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto am
aj:
	if a4 == 0 {
		goto v
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dv
	cq = Fn3680(m, b+336)
	a = m.M
	if cq == 0 {
		goto v
	}
	goto u
h:
	N = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto B
aD:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
aS:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	ah = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aT:
	N = base.I64_extend_i32_u(ah) | -2212217395085312
	goto B
aE:
	bb = 9221120237041090560
	goto aF
G:
	ct = 0
	af = Fn3674(m, ct, 4)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	x = af + cu
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(e, float64(0))
	if uint64(bc) < 4294967296 {
		goto aU
	}
	ag = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	ah = af
	goto aT
aU:
	ag = 1
	goto aV
i:
	O = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto C
aG:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
aW:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	ak = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aX:
	O = base.I64_extend_i32_u(ak) | -2212217395085312
	goto C
aH:
	bg = 9221120237041090560
	goto aI
H:
	cv = 0
	ai = Fn3674(m, cv, 4)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ai + cw
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(h, float64(0))
	if uint64(bh) < 4294967296 {
		goto aY
	}
	aj = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aj
	ak = ai
	goto aX
aY:
	aj = 1
	goto aZ
j:
	P = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto D
aJ:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
a0:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a1:
	P = base.I64_extend_i32_u(an) | -2212217395085312
	goto D
aK:
	bl = 9221120237041090560
	goto aL
I:
	cx = 0
	al = Fn3674(m, cx, 4)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	z = al + cy
	bm = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(i, float64(0))
	if uint64(bm) < 4294967296 {
		goto a2
	}
	am = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = am
	an = al
	goto a1
a2:
	am = 1
	goto a3
aN:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aO
	}
a4:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a5:
	Q = base.I64_extend_i32_u(aq) | -2212217395085312
	goto E
aM:
	bn = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bn) {
		goto a6
	}
	bo = bn
a7:
	Q = bo
	goto E
a6:
	bo = 9221120237041090560
	goto a7
J:
	cz = 0
	ao = Fn3674(m, cz, 4)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ao + cA
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(g, float64(0))
	if uint64(bp) < 4294967296 {
		goto a8
	}
	ap = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ap
	aq = ao
	goto a5
a8:
	ap = 1
	goto a9
aQ:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto aR
	}
ba:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bb:
	R = base.I64_extend_i32_u(at) | -2212217395085312
	goto F
aP:
	bq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bq) {
		goto bc
	}
	br = bq
bd:
	R = br
	goto F
bc:
	br = 9221120237041090560
	goto bd
K:
	cB = 0
	ar = Fn3674(m, cB, 4)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ar + cC
	bs = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(bs) < 4294967296 {
		goto be
	}
	as = 2
bf:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	at = ar
	goto bb
be:
	as = 1
	goto bf
e:
	S = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
ao:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
bg:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bh:
	S = base.I64_extend_i32_u(ay) | -2212217395085312
	goto w
ap:
	bx = 9221120237041090560
	goto aq
L:
	cG = 0
	aw = Fn3674(m, cG, 4)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aw + cH
	by = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(j, float64(0))
	if uint64(by) < 4294967296 {
		goto bi
	}
	ax = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ax
	ay = aw
	goto bh
bi:
	ax = 1
	goto bj
f:
	T = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto x
ar:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto f
	}
bk:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bl:
	T = base.I64_extend_i32_u(aB) | -2212217395085312
	goto x
as:
	bC = 9221120237041090560
	goto at
M:
	cI = 0
	az = Fn3674(m, cI, 4)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	D = az + cJ
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(n, float64(0))
	if uint64(bD) < 4294967296 {
		goto bm
	}
	aA = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aA
	aB = az
	goto bl
bm:
	aA = 1
	goto bn
g:
	U = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto y
au:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
bo:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bp:
	U = base.I64_extend_i32_u(aE) | -2212217395085312
	goto y
av:
	bH = 9221120237041090560
	goto aw
N:
	cK = 0
	aC = Fn3674(m, cK, 4)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aC + cL
	bI = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(o, float64(0))
	if uint64(bI) < 4294967296 {
		goto bq
	}
	aD = 2
br:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	aE = aC
	goto bp
bq:
	aD = 1
	goto br
ay:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto az
	}
bs:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	aH = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bt:
	V = base.I64_extend_i32_u(aH) | -2212217395085312
	goto z
ax:
	bJ = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bJ) {
		goto bu
	}
	bK = bJ
bv:
	V = bK
	goto z
bu:
	bK = 9221120237041090560
	goto bv
O:
	cM = 0
	aF = Fn3674(m, cM, 4)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aF + cN
	bL = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(l, float64(0))
	if uint64(bL) < 4294967296 {
		goto bw
	}
	aG = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aG
	aH = aF
	goto bt
bw:
	aG = 1
	goto bx
aB:
	if base.F64_ge(k, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto aC
	}
by:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bz:
	W = base.I64_extend_i32_u(aK) | -2212217395085312
	goto A
aA:
	bM = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bM) {
		goto bA
	}
	bN = bM
bB:
	W = bN
	goto A
bA:
	bN = 9221120237041090560
	goto bB
P:
	cO = 0
	aI = Fn3674(m, cO, 4)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aI + cP
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(k, float64(0))
	if uint64(bO) < 4294967296 {
		goto bC
	}
	aJ = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aJ
	aK = aI
	goto bz
bC:
	aJ = 1
	goto bD
ak:
	cU = Fn3696(m, aN, aM)
	a = m.M
	t = cU
	goto al
c:
	X = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto q
W:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto c
	}
bE:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	aT = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
bF:
	X = base.I64_extend_i32_u(aT) | -2212217395085312
	goto q
X:
	bW = 9221120237041090560
	goto Y
Q:
	cZ = 0
	aR = Fn3674(m, cZ, 4)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aR + c0
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(r, float64(0))
	if uint64(bX) < 4294967296 {
		goto bG
	}
	aS = 2
bH:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aS
	aT = aR
	goto bF
bG:
	aS = 1
	goto bH
d:
	Y = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto r
Z:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto d
	}
bI:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	aW = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
bJ:
	Y = base.I64_extend_i32_u(aW) | -2212217395085312
	goto r
aa:
	b1 = 9221120237041090560
	goto ab
R:
	c1 = 0
	aU = Fn3674(m, c1, 4)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aU + c2
	b2 = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(s, float64(0))
	if uint64(b2) < 4294967296 {
		goto bK
	}
	aV = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aV
	aW = aU
	goto bJ
bK:
	aV = 1
	goto bL
ad:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bM
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto ae
	}
bM:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bN:
	Z = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto s
ac:
	b3 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(b3) {
		goto bO
	}
	b4 = b3
bP:
	Z = b4
	goto s
bO:
	b4 = 9221120237041090560
	goto bP
S:
	c3 = 0
	aX = Fn3674(m, c3, 4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aX + c4
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(p, float64(0))
	if uint64(b5) < 4294967296 {
		goto bQ
	}
	aY = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aY
	aZ = aX
	goto bN
bQ:
	aY = 1
	goto bR
ag:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto ah
	}
bS:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bT:
	aa = base.I64_extend_i32_u(a2) | -2212217395085312
	goto t
af:
	b6 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(b6) {
		goto bU
	}
	b7 = b6
bV:
	aa = b7
	goto t
bU:
	b7 = 9221120237041090560
	goto bV
T:
	c5 = 0
	a0 = Fn3674(m, c5, 4)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	L = a0 + c6
	b8 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(q, float64(0))
	if uint64(b8) < 4294967296 {
		goto bW
	}
	a1 = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	a2 = a0
	goto bT
bW:
	a1 = 1
	goto bX
}
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cf, b, cg, ch, ac, d, w, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ad, ae, ct, af, cu, x, ag, ah, cv, ai, cw, y, aj, ak int32
	var cx, al, cy, z, am, an, cz, ao, cA, A, ap, aq, cB, ar, cC, B int32
	var as, at, cD, cE, cF, au, av, cG, aw, cH, C, ax, ay, cI, az, cJ int32
	var D, aA, aB, cK, aC, cL, E, aD, aE, cM, aF, cN, F, aG, aH, cO int32
	var aI, cP, G, aJ, aK, cQ, cR, aL, aM, aN, H, v, cS, cT, cU, t int32
	var u, aO, cV, cW, cX, cY, aP, aQ, cZ, aR, c0, I, aS, aT, c1, aU int32
	var c2, J, aV, aW, c3, aX, c4, K, aY, aZ, c5, a0, c6, L, a1, a2 int32
	var c7 int32
	var c, c8, c9, da, db, dc, dd, de, df, a3, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, a4, du, dv, a5, a6, dw, dx, dy int64
	var a7, a8, a9, ba, bb, bc, N, bd, be, bf, bg, bh, O, bi, bj, bk int64
	var bl, bm, P, bn, bo, bp, Q, bq, br, bs, R, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, bt, bu, bv, bw, bx, by, S, bz, bA, bB int64
	var bC, bD, T, bE, bF, bG, bH, bI, U, bJ, bK, bL, V, bM, bN, bO int64
	var W, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, bP, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, bQ, bR, eg, eh, bS, bT, bU, bV, bW, bX, X, bY, bZ, b0 int64
	var b1, b2, Y, b3, b4, b5, Z, b6, b7, b8, aa, ei, ej, ek, el, em int64
	var en, b9 int64
	var ab, ca, eo, ep, cb, cc, cd, ce, eq, e, f, g, h, i, er, j float64
	var k, l, n, o, es, et, eu, p, q, r, s float64
	cf = m.G0
	b = cf - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg-(b+960)) < 131073 {
		goto k
	}
	Fn1427(m, b+960)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
k:
	c = 0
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
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	d = ac + l1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	ab = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = base.I64_extend_i32_u(w) & 255
	if 1 < uint32((w+-1)&255) {
		goto U
	}
	ca = float64(0)
	if base.F64_gt(ab, ca)|base.F64_lt(ab, ca) == 1 {
		goto l
	}
b:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	m.G0 = b + 3024
	return
a:
	return
l:
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if da != 1 {
		goto m
	}
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db != 1 {
		goto m
	}
	eo = *(*float64)(unsafe.Add(a, uint32(l3)))
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(eo, ep) == 0 {
		goto n
	}
	goto b
U:
	if w&255 == 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c9
	ci = Fn3680(m, b+544)
	a = m.M
	if ci == 0 {
		goto b
	}
	goto l
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(a3+-1) {
		goto V
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l4)))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto o
	}
p:
	ee = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	Fn3806(m, b+944, b+64, 84560, 1216880)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	Fn3806(m, b+912, b+48, 135360, 1216952)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(l1)
	eg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eh
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bS
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = -536561674195672
	p = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	q = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto c
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto W
	}
	bV = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(bV) {
		goto X
	}
	bW = bV
Y:
	X = bW
q:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bZ = bY + -1
	if 3 < uint64(bZ) {
		goto d
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto Z
	}
	b0 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b0) {
		goto aa
	}
	b1 = b0
ab:
	Y = b1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Y
	switch aP + -1 {
	case 0:
		goto ac
	default:
	case 3:
		goto ad
	}
ae:
	Z = base.I64_extend_i32_u(aP)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
s:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	switch aQ + -1 {
	case 0:
		goto af
	default:
	case 3:
		goto ag
	}
ah:
	aa = base.I64_extend_i32_u(aQ)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
t:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = -536561674195656
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	ei = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn2513(m, b+3008, b+32, b+16, b, 6, b+560)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
m:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = df
	cj = Fn3800(m, b+528, b+512)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj < 1 {
		goto b
	}
	goto n
o:
	di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dl
	Fn3806(m, b+928, b+480, 145608, 1216448)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dp
	Fn3806(m, b+896, b+464, 84560, 1216520)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dr
	Fn3806(m, b+880, b+448, 135360, 1216592)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if cp != 6 {
		goto ai
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dt
	Fn1927(m, b+784, b+352)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(a4+-1) {
		goto aj
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto u
	}
v:
	dQ = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dQ
	dR = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dR
	Fn3806(m, b+848, b+240, 84560, 1216808)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dS
	es = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = es
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dT
	et = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = et
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aM = 72
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[17]))))
	H = aL * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	if uint32(cS) <= uint32(v) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18]))) = v + aN
	cT = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(cT+int32(uint32(v)>>4)))) = uint8(aM)
	t = v
al:
	u = ac + t
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -536561674195672
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dV
	Fn3768(m, t, aO, b+224)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	Fn3768(m, t, 2, b+208)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dZ
	Fn3768(m, t, 3, b+192)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d1
	Fn3768(m, t, 4, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 6
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = -536561674195656
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = base.F64_convert_i32_u(t)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	Fn1776(m, b+3008, b+160, b+144, b+128)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
am:
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d7
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = eu
an:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ed
	Fn2464(m, b+3008, b+112, b+96, b+80)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto b
V:
	if a3 == 0 {
		goto p
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dh
	cl = Fn3680(m, b+496)
	a = m.M
	if cl == 0 {
		goto p
	}
	goto o
ai:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dG
	Fn3806(m, b+3008, b+432, 86128, 1677392)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dH
	er = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = er
	dI = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dJ
	Fn3806(m, b+3008, b+416, 84560, 1677464)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bt
	j = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	k = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	l = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto e
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ao
	}
	bw = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bw) {
		goto ap
	}
	bx = bw
aq:
	S = bx
w:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = -536561674195672
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto f
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ar
	}
	bB = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bB) {
		goto as
	}
	bC = bB
at:
	T = bC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto g
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto au
	}
	bG = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bG) {
		goto av
	}
	bH = bG
aw:
	U = bH
y:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	switch av + -1 {
	case 0:
		goto ax
	default:
	case 3:
		goto ay
	}
az:
	V = base.I64_extend_i32_u(av)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
z:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	switch au + -1 {
	case 0:
		goto aA
	default:
	case 3:
		goto aB
	}
aC:
	W = base.I64_extend_i32_u(au)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
A:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = -536561674195656
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	dK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dP
	Fn2513(m, b+864, b+400, b+384, b+368, 7, b+624)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto an
u:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	Fn3806(m, b+3008, b+320, 86128, 1216664)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = eq
	dx = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dx
	dy = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dy
	Fn3806(m, b+3008, b+304, 84560, 1216736)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	e = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	f = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	g = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto h
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aD
	}
	ba = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ba) {
		goto aE
	}
	bb = ba
aF:
	N = bb
B:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = -536561674195672
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	be = bd + -1
	if 3 < uint64(be) {
		goto i
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aG
	}
	bf = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bf) {
		goto aH
	}
	bg = bf
aI:
	O = bg
C:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto j
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aJ
	}
	bk = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bk) {
		goto aK
	}
	bl = bk
aL:
	P = bl
D:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = P
	switch ad + -1 {
	case 0:
		goto aM
	default:
	case 3:
		goto aN
	}
aO:
	Q = base.I64_extend_i32_u(ad)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	switch ae + -1 {
	case 0:
		goto aP
	default:
	case 3:
		goto aQ
	}
aR:
	R = base.I64_extend_i32_u(ae)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
F:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = -536561674195656
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = R
	dz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	Fn2513(m, b+3008, b+288, b+272, b+256, 7, b+712)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto am
aj:
	if a4 == 0 {
		goto v
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dv
	cq = Fn3680(m, b+336)
	a = m.M
	if cq == 0 {
		goto v
	}
	goto u
h:
	N = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto B
aD:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
aS:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	ah = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aT:
	N = base.I64_extend_i32_u(ah) | -2212217395085312
	goto B
aE:
	bb = 9221120237041090560
	goto aF
G:
	ct = 0
	af = Fn3674(m, ct, 4)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	x = af + cu
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(e, float64(0))
	if uint64(bc) < 4294967296 {
		goto aU
	}
	ag = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ag
	ah = af
	goto aT
aU:
	ag = 1
	goto aV
i:
	O = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto C
aG:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
aW:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	ak = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aX:
	O = base.I64_extend_i32_u(ak) | -2212217395085312
	goto C
aH:
	bg = 9221120237041090560
	goto aI
H:
	cv = 0
	ai = Fn3674(m, cv, 4)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ai + cw
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = base.F64_lt(h, float64(0))
	if uint64(bh) < 4294967296 {
		goto aY
	}
	aj = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aj
	ak = ai
	goto aX
aY:
	aj = 1
	goto aZ
j:
	P = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto D
aJ:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
a0:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a1:
	P = base.I64_extend_i32_u(an) | -2212217395085312
	goto D
aK:
	bl = 9221120237041090560
	goto aL
I:
	cx = 0
	al = Fn3674(m, cx, 4)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	z = al + cy
	bm = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(z))) = base.F64_lt(i, float64(0))
	if uint64(bm) < 4294967296 {
		goto a2
	}
	am = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = am
	an = al
	goto a1
a2:
	am = 1
	goto a3
aN:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto aO
	}
a4:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aq = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a5:
	Q = base.I64_extend_i32_u(aq) | -2212217395085312
	goto E
aM:
	bn = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bn) {
		goto a6
	}
	bo = bn
a7:
	Q = bo
	goto E
a6:
	bo = 9221120237041090560
	goto a7
J:
	cz = 0
	ao = Fn3674(m, cz, 4)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ao + cA
	bp = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(g, float64(0))
	if uint64(bp) < 4294967296 {
		goto a8
	}
	ap = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ap
	aq = ao
	goto a5
a8:
	ap = 1
	goto a9
aQ:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto aR
	}
ba:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	at = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bb:
	R = base.I64_extend_i32_u(at) | -2212217395085312
	goto F
aP:
	bq = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bq) {
		goto bc
	}
	br = bq
bd:
	R = br
	goto F
bc:
	br = 9221120237041090560
	goto bd
K:
	cB = 0
	ar = Fn3674(m, cB, 4)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ar + cC
	bs = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(f, float64(0))
	if uint64(bs) < 4294967296 {
		goto be
	}
	as = 2
bf:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	at = ar
	goto bb
be:
	as = 1
	goto bf
e:
	S = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto w
ao:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
bg:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bh:
	S = base.I64_extend_i32_u(ay) | -2212217395085312
	goto w
ap:
	bx = 9221120237041090560
	goto aq
L:
	cG = 0
	aw = Fn3674(m, cG, 4)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	C = aw + cH
	by = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(j, float64(0))
	if uint64(by) < 4294967296 {
		goto bi
	}
	ax = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ax
	ay = aw
	goto bh
bi:
	ax = 1
	goto bj
f:
	T = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto x
ar:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto f
	}
bk:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bl:
	T = base.I64_extend_i32_u(aB) | -2212217395085312
	goto x
as:
	bC = 9221120237041090560
	goto at
M:
	cI = 0
	az = Fn3674(m, cI, 4)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	D = az + cJ
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(n, float64(0))
	if uint64(bD) < 4294967296 {
		goto bm
	}
	aA = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aA
	aB = az
	goto bl
bm:
	aA = 1
	goto bn
g:
	U = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto y
au:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
bo:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bp:
	U = base.I64_extend_i32_u(aE) | -2212217395085312
	goto y
av:
	bH = 9221120237041090560
	goto aw
N:
	cK = 0
	aC = Fn3674(m, cK, 4)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aC + cL
	bI = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(o, float64(0))
	if uint64(bI) < 4294967296 {
		goto bq
	}
	aD = 2
br:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aD
	aE = aC
	goto bp
bq:
	aD = 1
	goto br
ay:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto az
	}
bs:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	aH = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bt:
	V = base.I64_extend_i32_u(aH) | -2212217395085312
	goto z
ax:
	bJ = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bJ) {
		goto bu
	}
	bK = bJ
bv:
	V = bK
	goto z
bu:
	bK = 9221120237041090560
	goto bv
O:
	cM = 0
	aF = Fn3674(m, cM, 4)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aF + cN
	bL = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(l, float64(0))
	if uint64(bL) < 4294967296 {
		goto bw
	}
	aG = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aG
	aH = aF
	goto bt
bw:
	aG = 1
	goto bx
aB:
	if base.F64_ge(k, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto aC
	}
by:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bz:
	W = base.I64_extend_i32_u(aK) | -2212217395085312
	goto A
aA:
	bM = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bM) {
		goto bA
	}
	bN = bM
bB:
	W = bN
	goto A
bA:
	bN = 9221120237041090560
	goto bB
P:
	cO = 0
	aI = Fn3674(m, cO, 4)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aI + cP
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(k, float64(0))
	if uint64(bO) < 4294967296 {
		goto bC
	}
	aJ = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aJ
	aK = aI
	goto bz
bC:
	aJ = 1
	goto bD
ak:
	cU = Fn3696(m, aN, aM)
	a = m.M
	t = cU
	goto al
c:
	X = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto q
W:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto c
	}
bE:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	aT = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
bF:
	X = base.I64_extend_i32_u(aT) | -2212217395085312
	goto q
X:
	bW = 9221120237041090560
	goto Y
Q:
	cZ = 0
	aR = Fn3674(m, cZ, 4)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aR + c0
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(r, float64(0))
	if uint64(bX) < 4294967296 {
		goto bG
	}
	aS = 2
bH:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aS
	aT = aR
	goto bF
bG:
	aS = 1
	goto bH
d:
	Y = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto r
Z:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto d
	}
bI:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	aW = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
bJ:
	Y = base.I64_extend_i32_u(aW) | -2212217395085312
	goto r
aa:
	b1 = 9221120237041090560
	goto ab
R:
	c1 = 0
	aU = Fn3674(m, c1, 4)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aU + c2
	b2 = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(s, float64(0))
	if uint64(b2) < 4294967296 {
		goto bK
	}
	aV = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aV
	aW = aU
	goto bJ
bK:
	aV = 1
	goto bL
ad:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bM
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto ae
	}
bM:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	aZ = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bN:
	Z = base.I64_extend_i32_u(aZ) | -2212217395085312
	goto s
ac:
	b3 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(b3) {
		goto bO
	}
	b4 = b3
bP:
	Z = b4
	goto s
bO:
	b4 = 9221120237041090560
	goto bP
S:
	c3 = 0
	aX = Fn3674(m, c3, 4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aX + c4
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(p, float64(0))
	if uint64(b5) < 4294967296 {
		goto bQ
	}
	aY = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aY
	aZ = aX
	goto bN
bQ:
	aY = 1
	goto bR
ag:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto ah
	}
bS:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bT:
	aa = base.I64_extend_i32_u(a2) | -2212217395085312
	goto t
af:
	b6 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(b6) {
		goto bU
	}
	b7 = b6
bV:
	aa = b7
	goto t
bU:
	b7 = 9221120237041090560
	goto bV
T:
	c5 = 0
	a0 = Fn3674(m, c5, 4)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	L = a0 + c6
	b8 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(q, float64(0))
	if uint64(b8) < 4294967296 {
		goto bW
	}
	a1 = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	a2 = a0
	goto bT
bW:
	a1 = 1
	goto bX
}
func Fn777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, b, as, at, e, d, au, av, y, g, aw, ax, z, ay, az, aA int32
	var A, aB, h, aC, B, aD, aE, aF, C, aG, i, aH, D, aI, aJ, aK int32
	var E, aL, j, aM, F, aN, aO, aP, G, aQ, k, aR, H, aS, aT, aU int32
	var I, aV, l, aW, J, aX, aY, aZ, K, a0, n, a1, L, a2, a3, a4 int32
	var N, a5, o, a6, O, a7, a8, a9, P, f, Q, ba, bb, bc, R, S int32
	var bd, be, bf, bg int32
	var c, T, bh, bi, bj, bk, x, U, bl, bm, bn, bo, bp, bq, br, V int64
	var W, bs, X, bt, bu, bv, p, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, Y, bG, bH, bI, q, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var Z, bT, bU, bV, r, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, aa int64
	var b6, b7, b8, s, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, ab, cj int64
	var ck, cl, t, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, ac, cw, cx int64
	var cy, u, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, ad, cJ, cK, cL int64
	var v, cM, cN, cO, cP, cQ, cR, cS, cT, cU, ae, cV, cW, cX, cY, cZ int64
	var c0, c1, af, ag, c2, c3, c4, c5, c6, c7, c8, c9, ah, ai, aj, ak int64
	var da, db, al int64
	var dc, dd, w, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq float64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG float64
	var dH, am, an, ao, ap, aq float64
	ar = m.G0
	b = ar - 3776
	m.G0 = b
	if 33030144 <= uint32(b+1696) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+1696)) < 131073 {
		goto b
	}
	Fn1427(m, b+1696)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	dc = *(*float64)(unsafe.Add(a, uint32(d)+696))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = dc
	if T != 1 {
		goto e
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = bi
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 1
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	w = base.F64_add(dd, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = w
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+704)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(d)+696)) = w
	if base.F64_ne(w, float64(0)) != 0 {
		an = w
		goto g
	}
	y = 3
	Fn1511(m, b+1680, y)
	a = m.M
	de = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	g = e + base.I32_trunc_sat_f64_u(de)
	aw = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aw)
	ax = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(ax)
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = x
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	if z != 0 {
		goto h
	}
	ay = Fn3774(m, 146536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ay)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bn
	Fn2020(m, b+3760, b+992, 1063952, b+976)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = br
	Fn3806(m, b+3760, b+960, 84560, 1162304)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = V
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	df = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bs
	A = 2
	Fn1511(m, b+1616, A)
	a = m.M
	dg = *(*float64)(unsafe.Add(a, uint32(d)+712))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+720)))
	Fn1511(m, b+1600, A)
	a = m.M
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	h = e + base.I32_trunc_sat_f64_u(dh)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dg
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aC)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if B != 0 {
		goto j
	}
	aD = Fn3774(m, 146576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aD)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bv
	Fn2020(m, b+3760, b+944, 1064024, b+928)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p
	by = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
	Fn3633(m, b+3760, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	di = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bF
	dj = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dj
	C = 2
	Fn1511(m, b+1568, C)
	a = m.M
	dk = *(*float64)(unsafe.Add(a, uint32(d)+728))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+736)))
	Fn1511(m, b+1552, C)
	a = m.M
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	i = e + base.I32_trunc_sat_f64_u(dl)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dk
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aH)
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if D != 0 {
		goto l
	}
	aI = Fn3774(m, 146600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aI)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Y
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bI
	Fn2020(m, b+3760, b+832, 1064096, b+816)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = q
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	Fn3633(m, b+3760, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bS
	dn = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dn
	E = 2
	Fn1511(m, b+1520, E)
	a = m.M
	do = *(*float64)(unsafe.Add(a, uint32(d)+744))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+752)))
	Fn1511(m, b+1504, E)
	a = m.M
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	j = e + base.I32_trunc_sat_f64_u(dp)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = do
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aM)
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if F != 0 {
		goto n
	}
	aN = Fn3774(m, 146624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aN)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bV
	Fn2020(m, b+3760, b+720, 1064168, b+704)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
o:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = r
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b3
	Fn3633(m, b+3760, b+688, b+672, b+656, b+640, b+624)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b5
	dr = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = dr
	G = 2
	Fn1511(m, b+1472, G)
	a = m.M
	ds = *(*float64)(unsafe.Add(a, uint32(d)+760))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+768)))
	Fn1511(m, b+1456, G)
	a = m.M
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	k = e + base.I32_trunc_sat_f64_u(dt)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = ds
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aR)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if H != 0 {
		goto p
	}
	aS = Fn3774(m, 146648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aS)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b8
	Fn2020(m, b+3760, b+608, 1064240, b+592)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
q:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = s
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	Fn3633(m, b+3760, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	du = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ci
	dv = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dv
	I = 2
	Fn1511(m, b+1424, I)
	a = m.M
	dw = *(*float64)(unsafe.Add(a, uint32(d)+776))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	Fn1511(m, b+1408, I)
	a = m.M
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	l = e + base.I32_trunc_sat_f64_u(dx)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = dw
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aW)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if J != 0 {
		goto r
	}
	aX = Fn3774(m, 146672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aX)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	Fn2020(m, b+3760, b+496, 1064312, b+480)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
s:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	co = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	Fn3633(m, b+3760, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cv
	dz = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dz
	K = 2
	Fn1511(m, b+1376, K)
	a = m.M
	dA = *(*float64)(unsafe.Add(a, uint32(d)+792))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+800)))
	Fn1511(m, b+1360, K)
	a = m.M
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	n = e + base.I32_trunc_sat_f64_u(dB)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = dA
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a1)
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if L != 0 {
		goto t
	}
	a2 = Fn3774(m, 146696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(a2)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	Fn2020(m, b+3760, b+384, 1064384, b+368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
u:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	Fn3633(m, b+3760, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	dC = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cI
	dD = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dD
	N = 2
	Fn1511(m, b+1328, N)
	a = m.M
	dE = *(*float64)(unsafe.Add(a, uint32(d)+808))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+816)))
	Fn1511(m, b+1312, N)
	a = m.M
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	o = e + base.I32_trunc_sat_f64_u(dF)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = dE
	a6 = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a6)
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	if O != 0 {
		goto v
	}
	a7 = Fn3774(m, 146720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(a7)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	Fn2020(m, b+3760, b+272, 1064456, b+256)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
w:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = v
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cT
	Fn3633(m, b+3760, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	P = 7
	Fn1511(m, b+1296, P)
	a = m.M
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	f = e + base.I32_trunc_sat_f64_u(dH)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(cU)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dm
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = di
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dq
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = du
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = dy
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = dC
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = dG
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if Q != 0 {
		goto x
	}
	ba = Fn3774(m, 146744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(ba)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cX
	Fn2020(m, b+3760, b+160, 1064528, b+144)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
y:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	Fn1534(m, b+3760, b+128, b+112)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(d)+696))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = am
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ag
	if af != ag {
		goto z
	}
	an = am
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	ao = float64(0)
	R = base.F64_lt(an, ao)
	if R != 0 {
		goto A
	}
	ap = ao
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ap
	if R != 0 {
		goto c
	}
d:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 3776
	return
a:
	return
e:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bk
	Fn1514(m, b+3744, b+1008)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
c:
	c6 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	c7 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	Fn3806(m, b+1648, b+64, 84560, 1162376)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	Fn3806(m, b+1632, b+48, 84576, 1162448)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ah = 4684284572186181632
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	da = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	Fn2464(m, b+3760, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
z:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	S = Fn3800(m, b+96, b+80)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	if S == 1 {
		goto C
	}
	aq = float64(0)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = aq
	if S != 1 {
		goto d
	}
	goto c
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(z)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(D)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(F)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(H)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(J)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(L)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(O)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(Q)
	goto y
A:
	ap = float64(1)
	goto B
C:
	aq = float64(1)
	goto D
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var at, b, au, av, aw, ax, h, ay, az, aA, aB, aC, aD, z, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, A, aX, B, aY, i, aZ, a0, j, a1, k, C, a2, a3, a4, a5 int32
	var D, e, E, a6, a7, a8, a9, l, F, ba, bb, bc, bd, G, d, H int32
	var be, bf, bg, bh int32
	var c, n, I, bi, bj, o, bk, bl, bm, bn, bo, bp, J, K, bq, br int64
	var bs, bt, L, N, bu, bv, bw, bx, by, bz, bA, bB, O, P, bC, bD int64
	var Q, R, p, bE, bF, bG, bH, bI, S, T, bJ, bK, bL, bM, bN, bO int64
	var U, V, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, W, bZ, b0, b1 int64
	var b2, b3, X, Y, b4, b5, b6, b7, b8, b9, Z, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, q, ck, cl, cm, cn, aa, f, co, cp, cq, cr int64
	var cs, ab, ct, cu, cv, cw, cx, cy, ac, cz, cA, cB, ad, cC, r, s int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, ae, cO, cP, af, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, ag, c5 int64
	var t, u, c6, c7, c8, c9, da, db, dc, dd, v, ah, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, ai int64
	var aj, ak, dr, al, am, an, ao, ds, ap, aq, dt, ar, as, g, du, w float64
	var dv, x, dw, dx, dy, dz, y, dA float64
	_ = aw
	at = m.G0
	b = at - 5408
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+1296)) < 131073 {
		goto f
	}
	Fn1427(m, b+1296)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	c = 0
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
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aw = base.B2i32(n&4294967167 != 67)
	if n&4294967167 != 67 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(I+-1) {
		goto l
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto g
	}
e:
	bX = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	Fn3806(m, b+3360, b+624, 84560, 1132352)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ds
	W = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	Fn3806(m, b+1264, b+608, 84576, 1132424)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	Fn804(m, b+1232, b+592)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	X = 4681560532128366592
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Y
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	Fn2469(m, b+3360, b+576, b+560, b+544, b+528)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if n&4294967167 != 67 {
		goto b
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(Z+-1) {
		goto m
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l5)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto h
	}
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto n
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
o:
	m.G0 = b + 5408
	return
a:
	return
g:
	o = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if o == 0 {
		goto d
	}
	if o != 7 {
		goto p
	}
	dr = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dr) == 0 {
		goto d
	}
p:
	h = base.I32_wrap_i64(o)
	if h != 33 {
		goto q
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bl
	Fn1896(m, b+1088, b+976)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bn
	ay = Fn3786(m, b+960, 26712, 6)
	a = m.M
	if ay == 0 {
		goto d
	}
r:
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bB
	Fn3806(m, b+3360, b+944, 99024, 1131992)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	z = Fn3786(m, b+928, 99032, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	if z != 0 {
		goto s
	}
	al = float64(1)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = al
	if z != 0 {
		goto u
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bD
	Fn3806(m, b+3360, b+912, 99024, 1132064)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Q
	aF = Fn3786(m, b+896, 99048, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	if aF != 0 {
		goto v
	}
	am = float64(1)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = am
u:
	p = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = p
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bE
	if 1 < uint64(p+-1) {
		goto x
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto i
	}
	goto c
l:
	if I == 0 {
		goto e
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bj
	ax = Fn3680(m, b+992)
	a = m.M
	if ax == 0 {
		goto e
	}
	goto g
d:
	bo = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bp
	Fn3806(m, b+1280, b+736, 84560, 1131848)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	Fn3806(m, b+1248, b+720, 84576, 1131920)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	Fn805(m, b+1216, b+704)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = 4681528646291161088
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	Fn2469(m, b+3360, b+688, b+672, b+656, b+640)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
q:
	if uint32(h&-5) < 3 {
		goto d
	}
	if h&-129 != 67 {
		goto r
	}
	goto d
s:
	al = float64(0)
	goto t
v:
	am = float64(0)
	goto w
i:
	bH = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	Fn3806(m, b+1232, b+864, 84560, 1132136)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	Fn3806(m, b+1200, b+848, 84576, 1132208)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bM
	Fn3806(m, b+1168, b+832, 99024, 1132280)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bO
	Fn805(m, b+1152, b+816)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	U = 4681544039453949952
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bU
	Fn2469(m, b+3360, b+800, b+784, b+768, b+752)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bW
	goto c
x:
	if p == 0 {
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bG
	aG = Fn3680(m, b+880)
	a = m.M
	if aG == 0 {
		goto c
	}
	goto i
h:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cd
	Fn3806(m, b+3360, b+496, 99024, 1132496)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if ce&4294967167 != 67 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cg
	Fn3806(m, b+3360, b+480, 99024, 1132568)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ch
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dt
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	Fn3806(m, b+3360, b+464, 97600, 1132640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	q = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = ar
	if 33030144 <= uint32(b+3360) {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+3360)) < 131073 {
		goto j
	}
	Fn1427(m, b+3360)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	aW = Fn3786(m, b+448, 99424, 4)
	a = m.M
	if aW == 0 {
		goto y
	}
	f = 195
	g = float64(0)
k:
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cp
	Fn3806(m, b+3360, b+416, 99432, 1132712)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	B = 0
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if cq&4294967167 != 67 {
		w = float64(0)
		i = B
		goto z
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	Fn3806(m, b+3360, b+400, 99432, 1132784)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ab
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ct
	du = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	w = du
	i = base.I32_wrap_i64(ab)
z:
	cu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cv
	Fn3806(m, b+3360, b+384, 99448, 1132856)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if cw&4294967167 != 67 {
		j = B
		x = float64(0)
		goto A
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	Fn3806(m, b+3360, b+368, 99448, 1132928)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ac
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cz
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	j = base.I32_wrap_i64(ac)
	x = dv
A:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	a1 = Fn3786(m, b+352, 99032, 5)
	a = m.M
	if a1 == 0 {
		goto B
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	C = k + l1
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(C)+96)))
	dw = *(*float64)(unsafe.Add(a, uint32(C)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	Fn3806(m, b+3360, b+336, 96520, 1133000)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	Fn3806(m, b+3360, b+320, 85760, 1133072)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cI
	Fn3806(m, b+1184, b+304, 99472, 1133144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cJ&4294967167 != 67 {
		goto C
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cL
	Fn3806(m, b+1152, b+288, 99472, 1133216)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cN
D:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cP
	D = 3
	Fn1511(m, b+1120, D)
	a = m.M
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	e = k + base.I32_trunc_sat_f64_u(dx)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = x
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	if E != 0 {
		goto E
	}
	a6 = Fn3774(m, 99488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(a6)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cS
	Fn2020(m, b+3360, b+272, 1058696, b+256)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
F:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cX
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c2
	Fn3633(m, b+3360, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
m:
	if Z == 0 {
		goto b
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	aQ = Fn3680(m, b+512)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto h
y:
	if q&4294967167 != 67 {
		f = 0
		g = float64(0)
		goto k
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	A = Fn3786(m, b+432, 97920, 15)
	a = m.M
	if A != 0 {
		goto G
	}
	as = float64(0)
H:
	if A != 0 {
		goto I
	}
	aa = 195
J:
	f = aa
	g = as
	goto k
G:
	as = ar
	goto H
I:
	aa = q
	goto J
B:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	a9 = Fn3786(m, b+160, 99048, 6)
	a = m.M
	if a9 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(l1)
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	F = l + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(F)+96)))
	dy = *(*float64)(unsafe.Add(a, uint32(F)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	Fn3806(m, b+3360, b+144, 96520, 1133288)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn3806(m, b+1216, b+128, 96416, 1133360)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = g
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c9
	Fn3806(m, b+3360, b+112, 99528, 1133432)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if da&4294967167 == 67 {
		goto K
	}
	v = 0
	y = float64(0)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = y
	G = 4
	Fn1511(m, b+1104, G)
	a = m.M
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	d = l + base.I32_trunc_sat_f64_u(dA)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if H != 0 {
		goto M
	}
	be = Fn3774(m, 99544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(be)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	de = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	Fn2020(m, b+3360, b+80, 1058768, b+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
N:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl
	Fn2469(m, b+3360, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
C:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(E)
	goto F
K:
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	Fn3806(m, b+1120, b+96, 99528, 1133504)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	v = dd
	y = dz
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(H)
	goto N
n:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto o
}
func Fn812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, c, d, t, u, v, f int32
	var g, w, x, h, y, i, j, k, z, A, B, C, D, l, n int64
	var e, o, E, F float64
	p = m.G0
	b = p - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+160)) < 131073 {
		goto d
	}
	Fn1427(m, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	c = s + l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
	e = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(d) & 255
	if 1 < uint32((d+-1)&255) {
		goto e
	}
	o = float64(0)
	if base.F64_gt(e, o)|base.F64_lt(e, o) == 1 {
		goto b
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2224
	return
a:
	return
b:
	E = *(*float64)(unsafe.Add(a, uint32(c)+2520))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = E
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	y = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn3806(m, b+144, b+64, 157088, 1203776)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = F
	i = 4684638065174511616
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn2469(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2528)) = uint8(f)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2520)) = l
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+2560)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+2552)) = l
	Fn3723(m, l1)
	a = m.M
	goto c
e:
	if d&255 == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	t = Fn3680(m, b+80)
	a = m.M
	if t == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, aK, aL, r, c, s, aM, aN, aO, aP, N, aQ, aR, aS, O int32
	var aT, P, aU, aV, aW, aX, aY, aZ, a0, w, Q, k, R, x, a1, a2 int32
	var a3, S, a4, a5, a6, a7, a8, t, T, f, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, y, bp, g, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, z, bH int32
	var bI, bJ, bK, bL, A, bM, bN, bO, h, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, i, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var d, U, V, cp, cq, cr, cs, W, B, ct, cu, X, cv, cw, cx, cy int64
	var cz, Y, j, cA, cB, cC, Z, cD, cE, cF, aa, cG, cH, ab, cI, cJ int64
	var cK, ac, ad, cL, cM, cN, cO, l, cP, C, ae, cQ, cR, D, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, n int64
	var E, af, u, ag, ah, ai, c9, da, db, dc, dd, de, df, aj, dg, dh int64
	var ak, di, dj, dk, dl, dm, al, am, dn, do, dp, dq, an, ao, dr, ds int64
	var dt, du, dv, dw, ap, aq, dx, dy, dz, dA, dB, dC, ar, as, dD, dE int64
	var F, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, q, at, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, au int64
	var av, aw, ax, G, ay, az, d7, d8, d9, ea, eb, ec, ed, aA int64
	var v, ee, o, ef, eg, H, eh, aB, ei, ej, aC, aD, ek, el, e, aE float64
	var aF, em, aG, en, I, eo, p, J, K, aH, ep, eq, er, es, et, eu float64
	var L, ev, aI float64
	aJ = m.G0
	b = aJ - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+1200)) < 131073 {
		goto g
	}
	Fn1427(m, b+1200)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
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
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	if aM != 7 {
		goto x
	}
	ee = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(ee) == 0 {
		goto b
	}
x:
	U = base.I64_extend_i32_u(s)
	o = base.F64_convert_i32_u(l1)
	ef = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = ef
	if V != 1 {
		goto y
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cq
z:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(aO)
	H = base.F64_add(eg, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = H
	W = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	eh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eh
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = o
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cu
	Fn2471(m, b+1008, b+816, b+800)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = v
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if X != 1 {
		goto A
	}
	if s != 1 {
		goto c
	}
	if base.F64_eq(aB, v) != 0 {
		goto b
	}
c:
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cz
	ei = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ei
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[21]))
	O = Fn3674(m, aR, 6)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	P = O + aT
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 233
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(O)
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cC
	Fn36(m, b+1120, b+752, l1, b+736, b+720, b+704)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ej = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ej
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cF
	Fn2483(m, b+960, b+688, b+672)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aa+-1) {
		goto B
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = o
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	ek = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	Fn2492(m, b+3264, b+640, b+624)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = o
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	if aY != 7 {
		goto C
	}
	el = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if base.I32_trunc_sat_f64_u(el) == 0 {
		goto b
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	e = float64(0)
D:
	aE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = aE
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ad
	if ac != ad {
		goto E
	}
	if base.F64_le(e, aE) != 0 {
		goto i
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = o
	d5 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d6
	Fn3806(m, b+1168, b+96, 84560, 1409840)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn3806(m, b+3264, b+80, 84576, 1409912)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aw
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	G = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if G&-129 != 67 {
		goto j
	}
	i = base.I32_trunc_sat_f64_u(aI)
	b8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if b8 != i {
		goto G
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = b9
G:
	ca = *(*int32)(unsafe.Add(a, _consts[48]))
	if ca != i {
		goto H
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = cb
H:
	cc = *(*int32)(unsafe.Add(a, _consts[50]))
	if cc != i {
		goto I
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = cd
I:
	ce = *(*int32)(unsafe.Add(a, _consts[52]))
	if ce != i {
		goto J
	}
	cf = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = cf
J:
	cg = *(*int32)(unsafe.Add(a, _consts[54]))
	if cg != i {
		goto K
	}
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = ch
K:
	ci = *(*int32)(unsafe.Add(a, _consts[56]))
	if ci != i {
		goto L
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = cj
L:
	ck = *(*int32)(unsafe.Add(a, _consts[58]))
	if ck != i {
		goto M
	}
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = cl
M:
	cm = *(*int32)(unsafe.Add(a, _consts[60]))
	if cm != i {
		goto j
	}
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = cn
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aI
	ay = 4685824438220881920
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = az
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	Fn3633(m, b+3264, b+64, b+48, b+32, b+16, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
b:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 3280
	return
a:
	return
y:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	Fn1514(m, b+3248, b+832)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto z
A:
	N = base.I32_wrap_i64(X)
	if N&-129 != 67 {
		goto N
	}
	if s&127 == 67 {
		goto O
	}
N:
	if N != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aB) != base.I32_trunc_sat_f64_u(v) {
		goto c
	}
	goto b
O:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cy
	aQ = Fn3787(m, b+784, b+768)
	a = m.M
	if aQ != 0 {
		goto b
	}
	goto c
B:
	if aa == 0 {
		goto h
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cH
	aW = Fn3680(m, b+656)
	a = m.M
	if aW != 0 {
		goto b
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = o
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(w)
	if w != 72 {
		goto P
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto k
	}
	k = base.I32_trunc_sat_f64_u(e)
Q:
	if 2147483646 < uint32(k) {
		goto l
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto l
	}
	R = base.I32_trunc_sat_f64_u(aF)
	x = r + R
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a1) <= uint32(k) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(a2) <= uint32(k) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(r+a3+k<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto R
	}
	D = 1
	I = base.F64_reinterpret_i64(l)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = I
e:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	n = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = n
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	eo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	t = base.B2i32(a8 == 1) & base.F64_eq(e, eo)
	if t != 0 {
		goto S
	}
	E = n
T:
	p = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if t != 0 {
		goto U
	}
	J = p
V:
	af = n & -129
	T = t & base.B2i32(af == 67)
	if t != 0 {
		y = T
		u = E
		K = J
		goto n
	}
	if af != 67 {
		y = T
		u = E
		K = J
		goto n
	}
	f = base.I32_trunc_sat_f64_u(p)
	a9 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a9 != f {
		goto W
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ba
W:
	bb = *(*int32)(unsafe.Add(a, _consts[48]))
	if bb != f {
		goto X
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = bc
X:
	bd = *(*int32)(unsafe.Add(a, _consts[50]))
	if bd != f {
		goto Y
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = be
Y:
	bf = *(*int32)(unsafe.Add(a, _consts[52]))
	if bf != f {
		goto Z
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bg
Z:
	bh = *(*int32)(unsafe.Add(a, _consts[54]))
	if bh != f {
		goto aa
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bi
aa:
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	if bj != f {
		goto ab
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = bk
ab:
	bl = *(*int32)(unsafe.Add(a, _consts[58]))
	if bl != f {
		goto ac
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bm
ac:
	bn = *(*int32)(unsafe.Add(a, _consts[60]))
	if bn != f {
		goto ad
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = bo
ad:
	y = 1
	u = n
	K = p
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = K
	aH = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	ah = 4685824163342974976
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = da
	Fn1710(m, b+1136, b+464, b+448)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if y == 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(p)
	bq = *(*int32)(unsafe.Add(a, _consts[46]))
	if bq != g {
		goto ae
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = br
ae:
	bs = *(*int32)(unsafe.Add(a, _consts[48]))
	if bs != g {
		goto af
	}
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = bt
af:
	bu = *(*int32)(unsafe.Add(a, _consts[50]))
	if bu != g {
		goto ag
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bv
ag:
	bw = *(*int32)(unsafe.Add(a, _consts[52]))
	if bw != g {
		goto ah
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bx
ah:
	by = *(*int32)(unsafe.Add(a, _consts[54]))
	if by != g {
		goto ai
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bz
ai:
	bA = *(*int32)(unsafe.Add(a, _consts[56]))
	if bA != g {
		goto aj
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = bB
aj:
	bC = *(*int32)(unsafe.Add(a, _consts[58]))
	if bC != g {
		goto ak
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bD
ak:
	bE = *(*int32)(unsafe.Add(a, _consts[60]))
	if bE != g {
		goto o
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = bF
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n
	if n != 1 {
		goto p
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if db != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_add(p, ep)
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	z = base.I32_wrap_i64(aj)
	if z != 72 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bH = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(eq))))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bH)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = 4629137466983448576
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ak
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if di != ak {
		goto an
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_lt(er, float64(30)) != 0 {
		goto r
	}
ao:
	A = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if A < 6 {
		goto f
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(es) == 0) != 0 {
		goto f
	}
	if A|128 == 195 {
		goto f
	}
	ap = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aq
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	Fn1765(m, b+3264, b+352, b+336)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dA
ap:
	ar = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	Fn1710(m, b+3264, b+320, b+304)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = F
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dF
	if z&-129 != 67 {
		goto s
	}
	if F&4294967167 != 67 {
		goto s
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dJ
	Fn3780(m, b+1056, b+256, b+240)
	a = m.M
t:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dQ
	q = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	L = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if q&-129 != 67 {
		goto u
	}
	h = base.I32_trunc_sat_f64_u(L)
	bP = *(*int32)(unsafe.Add(a, _consts[46]))
	if bP != h {
		goto aq
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = bQ
aq:
	bR = *(*int32)(unsafe.Add(a, _consts[48]))
	if bR != h {
		goto ar
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = bS
ar:
	bT = *(*int32)(unsafe.Add(a, _consts[50]))
	if bT != h {
		goto as
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bU
as:
	bV = *(*int32)(unsafe.Add(a, _consts[52]))
	if bV != h {
		goto at
	}
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = bW
at:
	bX = *(*int32)(unsafe.Add(a, _consts[54]))
	if bX != h {
		goto au
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bY
au:
	bZ = *(*int32)(unsafe.Add(a, _consts[56]))
	if bZ != h {
		goto av
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = b0
av:
	b1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b1 != h {
		goto aw
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = b2
aw:
	b3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if b3 != h {
		goto u
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = b4
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = L
	at = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = q
	if q&4294967167 != 67 {
		goto v
	}
	if at&4294967167 != 67 {
		goto v
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dU
	Fn3780(m, b+3264, b+224, b+208)
	a = m.M
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dW
w:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d4
	e = aH
	goto D
E:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cO
	aZ = Fn3800(m, b+608, b+592)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 0 < aZ {
		goto F
	}
	goto i
P:
	if w&127 != 67 {
		goto ax
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cZ
	Fn1679(m, b+3264, b+544, b+528)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c1
	goto e
k:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ay
	}
	Q = 0
az:
	k = Q
	goto Q
ay:
	Q = -1
	goto az
l:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cV
	Fn2471(m, b+1040, b+512, b+496)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(R)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cQ
	Fn2157(m, b+3264, b+480, k)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	en = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	D = cR
	I = en
	goto m
R:
	if l&4398046511104 == 0 {
		goto aA
	}
	S = b + 3264
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	em = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	C = cP
	aG = em
aB:
	if base.I32_wrap_i64(C) != 0 {
		D = C
		I = aG
		goto m
	}
	goto d
aA:
	C = int64(uint64(l)>>43) & 255
	aG = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aB
ax:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c5
	Fn2471(m, b+3264, b+576, b+560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c7
	goto e
S:
	E = U
	goto T
U:
	J = v
	goto V
p:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = df
	Fn1974(m, b+1072, b+432, b+416)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto q
al:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	Fn2465(m, b+1152, b+400)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto am
r:
	if z&-129 != 67 {
		goto aC
	}
	al = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn3780(m, b+3264, b+128, b+112)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dq
aD:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dw
	goto q
an:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	bJ = Fn3800(m, b+384, b+368)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 1 {
		goto ao
	}
	goto r
aC:
	an = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ao
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn1593(m, b+3264, b+160, b+144)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = du
	goto aD
f:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dC
	goto ap
s:
	if aj != 1 {
		goto aE
	}
	if F == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
		et = *(*float64)(unsafe.Add(a, uint32(b)+1072))
		eu = *(*float64)(unsafe.Add(a, uint32(b)+1136))
		*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_add(et, eu)
		goto t
	}
aE:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	Fn1593(m, b+3264, b+288, b+272)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dP
	goto t
v:
	if q != 1 {
		goto aF
	}
	if at == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
		ev = *(*float64)(unsafe.Add(a, uint32(b)+1088))
		*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_add(L, ev)
		goto w
	}
aF:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d0
	Fn1593(m, b+3264, b+192, b+176)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d2
	goto w
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aE, b, aF, aG, g, c, aH, H, aI, aJ, t, aK, I, aL, aM, aN int32
	var aO, h, p, i, aP, aQ, aR, aS, u, J, d, K, aT, aU, aV, aW int32
	var aX, aY, L, aZ, a0, a1, a2, N, a3, a4, O, P, a5, a6, a7, a8 int32
	var Q, a9, R, S, ba, q, v, bb, bc, bd, be, bf, bg, T, bh, bi int32
	var bj, w, bk, bl, bm, x, bn, bo, bp, bq, y, z, A int32
	var e, U, br, bs, bt, bu, bv, V, bw, bx, by, bz, bA, bB, B, bC int64
	var W, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, X, Y, C, bT, bU, bV, bW, bX, bY, Z, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, aa, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, ab, cp, cq, cr, ac, cs, ct, cu, ad, cv int64
	var cw, ae, af, cx, cy, cz, ag, cA, cB, ah, ai, aj, cC, cD, cE, cF int64
	var cG, cH, r, ak, al, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, am, cW, cX, cY, D, cZ, c0, c1, j, c2, c3, c4, c5 int64
	var an, s, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, ao, dg, dh, di, dj, k, f, dk, dl, ap, aq, dm, dn, do, dp float64
	var E, dq, dr, ds, ar, dt, as, du, at, au, dv, av, aw, ax, l, ay float64
	var F, az, dw, dx, dy, dz, aA, dA, dB, n, aB, dC, o, aC, G, aD float64
	var dD, dE float64
	_, _ = aP, aQ
	aE = m.G0
	b = aE - 5120
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aF-(b+976)) < 131073 {
		goto j
	}
	Fn1427(m, b+976)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	c = g + l1
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	H = g + aH
	U = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	df = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = br
	Fn3806(m, b+928, b+736, 95312, 1127816)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bv
	Fn2475(m, b+960, b+720, b+704)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t = base.I32_wrap_i64(V)
	if t != 33 {
		goto B
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
	Fn1896(m, b+832, b+688)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	aK = Fn3786(m, b+672, 26712, 6)
	a = m.M
	ao = base.F64_convert_i32_s(aK)
C:
	I = b + 960
	if base.F64_eq(ao, float64(0)) != 0 {
		h = I
		goto d
	}
	if V&4294967295 != 7 {
		goto D
	}
	dg = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		h = I
		goto d
	}
D:
	bA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	Fn3806(m, b+944, b+656, 95992, 1127888)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = B
	bC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(l6))) = bC
	if base.I32_wrap_i64(B) != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 0
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = W
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if bD != W {
		goto E
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.F64_gt(dh, float64(0)) != 0 {
		goto l
	}
k:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bQ
	h = b + 928
d:
	bR = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = bS
	k = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X != 1 {
		goto F
	}
	if base.F64_ne(k, float64(1)) != 0 {
		goto G
	}
	f = float64(-1)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Y
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if C != Y {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	dk = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_add(dk, f)
I:
	dl = *(*float64)(unsafe.Add(a, uint32(c)+376))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = dl
	if Z != 1 {
		goto J
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = b0
K:
	ap = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = base.F64_add(ap, float64(1))
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b6
	aq = *(*float64)(unsafe.Add(a, uint32(l6)))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+912))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	J = 6
	Fn1511(m, b+896, J)
	a = m.M
	dn = *(*float64)(unsafe.Add(a, uint32(b)+896))
	d = g + base.I32_trunc_sat_f64_u(dn)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	do = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = do
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(b8)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dp
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aq
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = dm
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = -4616189618054758400
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	if K != 0 {
		goto L
	}
	aT = Fn3774(m, 96008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aT)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cc
	Fn2020(m, b+3072, b+528, 1057904, b+512)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
M:
	E = base.F64_convert_i32_u(l1)
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if cf != 1 {
		goto m
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cg != 1 {
		goto m
	}
	dq = *(*float64)(unsafe.Add(a, uint32(l6)))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_gt(dq, dr) != 0 {
		goto n
	}
N:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	Fn1559(m, b+3072, b+464, 95376, b+448, 1058048, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	dB = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	cW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	Fn963(m, b+3072, b, b+432, b+416)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = E
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = n
	D = base.I64_extend_i32_u(w) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = D
	if 1 < uint32((w+-1)&255) {
		goto O
	}
	aB = float64(0)
	if base.F64_gt(n, aB)|base.F64_lt(n, aB) != 1 {
		goto e
	}
	j = D
	o = n
o:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j
	if 1 < uint64(j+-1) {
		goto P
	}
	aC = float64(0)
	if base.F64_gt(o, aC)|base.F64_lt(o, aC) != 1 {
		goto f
	}
c:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		goto Q
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	y = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z < 6 {
		goto p
	}
	if z&2147483519 == 67 {
		goto p
	}
	dE = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dE) != 0) != 0 {
		A = y
		goto R
	}
p:
	A = b
R:
	db = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
S:
	m.G0 = b + 5120
	return
a:
	return
B:
	ao = base.F64_convert_i32_u(base.B2i32(2 < uint32(t&-5)) & base.B2i32(t&-129 != 67))
	goto C
l:
	if B != 1 {
		goto q
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if bI != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	di = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dj = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_add(di, dj)
	h = b + 928
	goto d
E:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bH
	aM = Fn3800(m, b+640, b+624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto k
	}
	goto l
q:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	Fn1974(m, b+3072, b+608, b+592)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bO
	h = b + 928
	goto d
g:
	f = float64(5000)
	goto b
r:
	if i != 1 {
		goto g
	}
	if p != 4 {
		goto g
	}
	f = float64(10000)
	goto b
T:
	if base.F64_ne(k, float64(4)) != 0 {
		goto g
	}
	f = float64(10000)
	goto b
s:
	aQ = base.B2i32(i != 1)
	if i != 1 {
		goto r
	}
	if p != 5 {
		goto r
	}
	f = float64(1.073741823e+09)
	goto b
U:
	if base.F64_ne(k, float64(5)) != 0 {
		goto T
	}
	f = float64(1.073741823e+09)
	goto b
t:
	if i != 1 {
		goto s
	}
	if p != 2 {
		goto s
	}
	f = float64(250)
	goto b
G:
	if base.F64_ne(k, float64(2)) != 0 {
		goto U
	}
	f = float64(250)
	goto b
F:
	p = base.I32_trunc_sat_f64_u(k)
	i = base.I32_wrap_i64(X)
	aP = base.B2i32(i != 1)
	if i != 1 {
		goto t
	}
	if p != 1 {
		goto t
	}
	f = float64(-1)
	goto b
H:
	bT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	Fn1974(m, b+3072, b+576, b+560)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
	goto I
J:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	Fn1514(m, b+3056, b+544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(K)
	goto M
n:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = co
	Fn1559(m, b+3072, b+320, 95376, b+304, 1057976, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	cp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	Fn963(m, b+3072, b, b+288, b+272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = E
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	ar = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(L) & 255
	if 33030144 <= uint32(b+3072) {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+3072)) < 131073 {
		goto u
	}
	Fn1427(m, b+3072)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
u:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ac
	if L&255 != 72 {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ar))))
	N = 0
	as = base.F64_convert_i32_u(a1)
W:
	if N != 0 {
		goto v
	}
	if base.F64_ne(as, float64(0)) != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
X:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	au = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(P) & 255
	if 33030144 <= uint32(b+3072) {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a5-(b+3072)) < 131073 {
		goto w
	}
	Fn1427(m, b+3072)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
w:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	if P&255 != 72 {
		goto Y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(au))))
	Q = 0
	av = base.F64_convert_i32_u(a7)
Z:
	if Q != 0 {
		goto x
	}
	if base.F64_ne(av, float64(0)) != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 0
aa:
	aw = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+792))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if aj != 1 {
		goto ab
	}
	q = base.B2i32(ai == 1) & base.F64_eq(aw, ax)
h:
	l = base.F64_convert_i32_s(q)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = l
	ay = float64(0)
	if base.F64_gt(l, ay)|base.F64_lt(l, ay) != 1 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	F = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(v) & 255
	if 1 < uint32((v+-1)&255) {
		goto ac
	}
	az = float64(0)
	if base.F64_gt(F, az)|base.F64_lt(F, az) == 1 {
		goto z
	}
A:
	be = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4607182418800017408
ad:
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cK
	dy = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dy
	if C == 1 {
		aA = aq
		goto ae
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn1523(m, b+3072, b+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	aA = dz
ae:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cN == 1 {
		T = b + 960
		goto af
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	Fn1523(m, b+3056, b+48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	T = b + 3056
af:
	dA = *(*float64)(unsafe.Add(a, uint32(T)))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cR
	Fn962(m, b+896, l1, b+32, base.F64_sub(aA, dA))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
m:
	ch = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	aV = Fn3800(m, b+496, b+480)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 1 {
		goto N
	}
	goto n
V:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ct
	Fn2465(m, b+3056, b+256)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	N = base.B2i32(cu != 1)
	as = dt
	goto W
v:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ad
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cw
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	Fn2471(m, b+800, b+240, b+224)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if a4 != 7 {
		l = float64(0)
		goto y
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+800))
	O = base.I32_trunc_sat_f64_u(du)
	if O == 0 {
		goto X
	}
	if O != 0 {
		goto ag
	}
	at = float64(1)
ah:
	l = at
	goto y
ag:
	at = float64(0)
	goto ah
Y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	Fn2465(m, b+3056, b+208)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	Q = base.B2i32(cz != 1)
	av = dv
	goto Z
x:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ag
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn2471(m, b+784, b+192, b+176)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto aa
ab:
	R = base.I32_wrap_i64(ai)
	S = base.I32_wrap_i64(aj)
	if S&-129 != 67 {
		goto ai
	}
	if R&-129 == 67 {
		cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = cC
		cD = *(*int64)(unsafe.Add(a, uint32(b)+896))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
		cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
		ba = Fn3787(m, b+160, b+144)
		a = m.M
		q = ba
		goto h
	}
ai:
	if S != R {
		q = 0
		goto h
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(ax))
	goto h
z:
	dw = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dw
	dx = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = dx
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = r
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	cI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	Fn2464(m, b+3072, b+112, b+96, b+80)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = -4616189618054758400
	goto ad
ac:
	if v&255 == 0 {
		goto A
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	bb = Fn3680(m, b+128)
	a = m.M
	if bb == 0 {
		goto A
	}
	goto z
e:
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	dC = *(*float64)(unsafe.Add(a, uint32(c)+120))
	j = c1
	o = dC
	goto o
O:
	if w&255 == 0 {
		goto e
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c0
	bk = Fn3680(m, b+400)
	a = m.M
	if bk != 0 {
		j = D
		o = n
		goto o
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = E
	bm = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4607182418800017408
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = base.I64_extend_i32_u(x) & 255
	if 1 < uint32((x+-1)&255) {
		goto aj
	}
	aD = float64(0)
	if base.F64_gt(G, aD)|base.F64_lt(G, aD) != 1 {
		goto i
	}
	goto c
P:
	if j == 0 {
		goto f
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	bl = Fn3680(m, b+384)
	a = m.M
	if bl != 0 {
		goto c
	}
	goto f
i:
	bo = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	dD = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dD
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c6
	Fn2475(m, b+3072, b+352, b+336)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
aj:
	if x&255 == 0 {
		goto i
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c5
	bn = Fn3680(m, b+368)
	a = m.M
	if bn != 0 {
		goto c
	}
	goto i
Q:
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = de
	goto S
}
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.M
	var aL, a, aM, aN, aO, aP, F, G, H, aQ, aR, aS, aT, aU, aV, I int32
	var J, aW, aX, aY, aZ, r, a0, d, q, a1, a2, K, a3, L, a4, N int32
	var O, P, a5, Q, R, a6, a7, S, T, a8, a9, ba, bb, U, V, W int32
	var bc, bd, be, bf, bg, X, bh, bi, bj, bk, Y, bl, bm, Z, bn, bo int32
	var bp, aa, bq, br, ab, ac, ad, bs, bt, ae, af, bu, bv, bw, bx, by int32
	var ag, bz, bA int32
	var c, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, s int64
	var bP, bQ, t, bR, bS, bT, bU, bV, bW, ah, ai, u, bX, bY, v, aj int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ak int64
	var ce, cf, cg, ch, ci, cj, ck, al, am, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, an, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, p, cV int64
	var e, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var f, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ao, ap, ds, dt, du, dv, aq, ar, dw, dx, g, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, as int64
	var i, at, w, au, dO, dP, x, y, av, dQ, dR, dS, dT, aw, j, ax float64
	var z, ay, dU, h, az, A, aA, dV, aB, aC, aD, k, aE, B, aF, l float64
	var aG, dW, C, n, o, aH, D, aI, aJ, E, aK float64
	_ = bh
	aL = m.G0
	a = aL - 3376
	m.G0 = a
	if 33030144 <= uint32(a+1296) {
		goto f
	}
	aM = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aM-(a+1296)) < 131073 {
		goto f
	}
	Fn1427(m, a+1296)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	bB = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bC
	Fn3806(m, a+1280, a+976, 148856, 1332584)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if bD == 1 {
		F = a + 1280
		goto l
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bF
	Fn1523(m, a+3360, a+960)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = a + 3360
l:
	i = *(*float64)(unsafe.Add(b, uint32(F)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
n:
	if H&10256 != 0 {
		goto b
	}
	bG = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bH
	Fn3806(m, a+1264, a+944, 159568, 1332656)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if bI != 1 {
		goto o
	}
	dO = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if base.F64_eq(dO, float64(0)) != 0 {
		goto c
	}
o:
	bJ = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bK
	Fn3806(m, a+3360, a+928, 147936, 1332728)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(a)+3368))
	if aS != 7 {
		goto p
	}
	dP = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	if base.I32_trunc_sat_f64_u(dP) == 0 {
		goto b
	}
p:
	bL = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bM
	Fn3806(m, a+1248, a+912, 147936, 1332800)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bO
	Fn3806(m, a+3360, a+896, 146088, 1332872)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	s = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	bP = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bQ
	Fn3806(m, a+3360, a+880, 146088, 1332944)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	t = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+3344)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = y
	if s != 1 {
		goto q
	}
	if t != 1 {
		goto b
	}
	if base.F64_eq(x, y) != 0 {
		goto c
	}
b:
	bV = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bW
	Fn3806(m, a+3360, a+832, 146088, 1333016)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ah
	aY = 0
	aZ = *(*int32)(unsafe.Add(b, _consts[21]))
	r = aZ + 831
	a0 = *(*int32)(unsafe.Add(b, _consts[1]))
	d = a0 + l2
	av = base.F64_convert_i32_u(l2)
	q = aY
r:
	u = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1240)))
	if u != 7 {
		goto s
	}
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	if base.I32_trunc_sat_f64_u(dQ) == 0 {
		goto c
	}
s:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bY
	Fn3806(m, a+3360, a+816, 149136, 1333088)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = v
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aj
	*(*int64)(unsafe.Add(b, uint32(l6)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l6))) = aj
	bZ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = b4
	if base.I32_wrap_i64(v) != 7 {
		goto t
	}
	dR = *(*float64)(unsafe.Add(b, uint32(l6)))
	if base.I32_trunc_sat_f64_u(dR) == 0 {
		goto u
	}
t:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b6
	Fn3806(m, a+3360, a+800, 159592, 1333160)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b7
	dS = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = dS
v:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 37
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cb
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3072)))
	dT = *(*float64)(unsafe.Add(b, uint32(d)+3064))
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cd
	Fn3806(m, a+3360, a+784, 123240, 1333232)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ak
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ce
	L = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3376)))
	aw = *(*float64)(unsafe.Add(b, uint32(d)+3368))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = base.I64_extend_i32_u(L) & 255
	if ak == 1 {
		N = a + 1264
		goto w
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cg
	Fn1523(m, a+3360, a+768)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	N = a + 3360
w:
	j = *(*float64)(unsafe.Add(b, uint32(N)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
y:
	if L&255 == 1 {
		h = aw
		goto z
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ci
	Fn1523(m, a+3344, a+752)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	h = dU
z:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto A
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
B:
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3424)))
	if a6 != 1 {
		goto C
	}
	dV = *(*float64)(unsafe.Add(b, uint32(d)+3416))
	if base.F64_eq(dV, base.F64_convert_i32_s(R&P)) != 0 {
		l = float64(0)
		goto e
	}
C:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ck
	Fn3806(m, a+3360, a+736, 159592, 1333304)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	al = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = al
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = aB
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = am
	if al != am {
		goto D
	}
	S = base.F64_gt(aB, float64(0))
	if S != 0 {
		goto g
	}
	if S != 0 {
		goto E
	}
	aC = float64(0)
F:
	l = aC
e:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = l
	aG = float64(0)
	if base.F64_gt(l, aG)|base.F64_lt(l, aG) != 1 {
		goto G
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cz
	Fn3806(m, a+1136, a+640, 159592, 1333448)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	dW = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = dW
	an = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = an
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cI
	Fn1132(m, a+3360, l2, a+624, a+608, a+592, a+576, a+560)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
G:
	if u != 9 {
		goto H
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cK
	Fn1996(m, a+3360, a+528)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cM
I:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cU
	Fn3806(m, a+3360, a+512, 86328, 1333592)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = p
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cV
	C = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	if p != 1 {
		goto J
	}
	if base.F64_eq(C, float64(22)) != 0 {
		goto h
	}
	if base.F64_eq(C, float64(24)) != 0 {
		goto i
	}
j:
	if q&1 == 0 {
		bw = 0
		bx = Fn3674(m, bw, 6)
		b = m.M
		by = *(*int32)(unsafe.Add(b, _consts[1]))
		ag = bx + by
		*(*int32)(unsafe.Add(b, uint32(ag)+4)) = l2
		*(*int32)(unsafe.Add(b, uint32(ag))) = r
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = g
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dJ
	Fn1139(m, a+3360, a+496, l2, a+480, a+464, a+448, a+432, a+416, a+400, a+384)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = av
	*(*uint8)(unsafe.Add(b, uint32(d)+3072)) = uint8(K)
	*(*float64)(unsafe.Add(b, uint32(d)+3064)) = dT
	if uint32(K&255) < 3 {
		goto K
	}
	Fn3723(m, l2)
	b = m.M
K:
	dK = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = dL
	q = 1
	goto r
a:
	return
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		G = 0
		goto L
	}
	at = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), at)), i)
	if base.F64_lt(w, float64(0)) != 0 {
		goto M
	}
	au = w
N:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(au))
L:
	H = G
	goto n
M:
	au = base.F64_add(w, at)
	goto N
c:
	bA = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bA == 0 {
		goto O
	}
	dM = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dN
P:
	m.G0 = a + 3376
	return
q:
	I = base.I32_wrap_i64(t)
	J = base.I32_wrap_i64(s)
	if J&-129 != 67 {
		goto Q
	}
	if I&-129 == 67 {
		goto R
	}
Q:
	if J != I {
		goto b
	}
	if base.I32_trunc_sat_f64_u(x) != base.I32_trunc_sat_f64_u(y) {
		goto b
	}
	goto c
R:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bU
	aW = Fn3787(m, a+864, a+848)
	b = m.M
	if aW != 0 {
		goto c
	}
	goto b
u:
	b8 = *(*int64)(unsafe.Add(b, uint32(l9)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l9)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b9
	goto v
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		O = 0
		goto S
	}
	ax = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), ax)), j)
	if base.F64_lt(z, float64(0)) != 0 {
		goto T
	}
	ay = z
U:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ay))
S:
	P = O
	goto y
T:
	ay = base.F64_add(z, ax)
	goto U
A:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		Q = 0
		goto V
	}
	az = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), az)), h)
	if base.F64_lt(A, float64(0)) != 0 {
		goto W
	}
	aA = A
X:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aA))
V:
	R = Q
	goto B
W:
	aA = base.F64_add(A, az)
	goto X
g:
	if u != 9 {
		goto Y
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cq
	Fn1996(m, a+1152, a+672)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
Z:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if cv == 1 {
		U = a + 1152
		goto aa
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cx
	Fn1523(m, a+3360, a+656)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	U = a + 3360
aa:
	k = *(*float64)(unsafe.Add(b, uint32(U)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ab
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ac:
	l = base.F64_convert_i32_u(W & 1)
	goto e
D:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = co
	T = Fn3800(m, a+720, a+704)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if T == -1 {
		goto g
	}
	if T == -1 {
		goto ad
	}
	aD = float64(0)
ae:
	l = aD
	goto e
E:
	aC = float64(1)
	goto F
ad:
	aD = float64(1)
	goto ae
Y:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cs
	Fn3806(m, a+3360, a+688, 48512, 1333376)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cu
	goto Z
ab:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		V = 0
		goto af
	}
	aE = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aE)), k)
	if base.F64_lt(B, float64(0)) != 0 {
		goto ag
	}
	aF = B
ah:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aF))
af:
	W = V
	goto ac
ag:
	aF = base.F64_add(B, aE)
	goto ah
H:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cO
	Fn3806(m, a+3360, a+544, 48512, 1333520)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cQ
	goto I
k:
	if af&2048 == 0 {
		goto d
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dv
	Fn3806(m, a+3360, a+224, 147936, 1335032)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aq
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dx
	Fn80(m, a+3360, l2, a+208, a+192)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto d
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ae = 0
		goto aj
	}
	aJ = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aJ)), n)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ak
	}
	aK = E
al:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
aj:
	af = ae
	goto k
h:
	if q&1 == 0 {
		bn = 0
		bo = Fn3674(m, bn, 6)
		b = m.M
		bp = *(*int32)(unsafe.Add(b, _consts[1]))
		aa = bo + bp
		*(*int32)(unsafe.Add(b, uint32(aa)+4)) = l2
		*(*int32)(unsafe.Add(b, uint32(aa))) = r
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = f
	db = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dm
	Fn1139(m, a+3360, a+176, l2, a+160, a+144, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if dn == 1 {
		ab = a + 1104
		goto am
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dp
	Fn1523(m, a+3360, a+48)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ab = a + 3360
am:
	o = *(*float64)(unsafe.Add(b, uint32(ab)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto an
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
ao:
	if ad&2048 == 0 {
		goto d
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dr
	Fn3806(m, a+3360, a+32, 147936, 1334528)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ao
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a))) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dt
	Fn1176(m, a+3360, l2, a+16, a)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto d
i:
	if q&1 == 0 {
		bi = 0
		bj = Fn3674(m, bi, 6)
		b = m.M
		bk = *(*int32)(unsafe.Add(b, _consts[1]))
		Y = bj + bk
		*(*int32)(unsafe.Add(b, uint32(Y)+4)) = l2
		*(*int32)(unsafe.Add(b, uint32(Y))) = r
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c7
	Fn1139(m, a+3360, a+368, l2, a+352, a+336, a+320, a+304, a+288, a+272, a+256)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if c8 == 1 {
		Z = a + 1104
		goto ap
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = da
	Fn1523(m, a+3360, a+240)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Z = a + 3360
ap:
	n = *(*float64)(unsafe.Add(b, uint32(Z)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
	goto k
J:
	X = base.I32_trunc_sat_f64_u(C)
	bh = base.B2i32(base.I32_wrap_i64(p) != 1)
	if base.I32_wrap_i64(p) != 1 {
		goto aq
	}
	if X == 22 {
		goto h
	}
aq:
	if base.I32_wrap_i64(p) != 1 {
		goto j
	}
	if X != 24 {
		goto j
	}
	goto i
an:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ac = 0
		goto ar
	}
	aH = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aH)), o)
	if base.F64_lt(D, float64(0)) != 0 {
		goto as
	}
	aI = D
at:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
ar:
	ad = ac
	goto ao
as:
	aI = base.F64_add(D, aH)
	goto at
ak:
	aK = base.F64_add(E, aJ)
	goto al
O:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(b, uint32(l0))) = as
	goto P
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bz, bA, dq, dr, ds, dt, du, ap, dv, dw, dx, bB, aq, dy, dz, bC int64
	var bD, ar, bE, as, bF, bG, H, bH, bI, bJ, dA, dB, dC, bK, at, dD int64
	var dE, bL, bM, au, bN, av, bO, bP, I, bQ, bR, bS, dF, bT, J, dG int64
	var dH, dI, dJ, k, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, aw, bU, dX, dY, dZ, d0, bV, d1, d2, d3, bW, bX, bY, ax, d4 int64
	var d5, d6, d7, K, d8, d9, ea, eb, bZ, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, b0, el, em, en, L, eo, ep, eq, er, b1, es, N, et, eu int64
	var ev, ew, b2, ex, ey, ez, b3, b4, eA, eB, eC, eD, l, b5, eE, eF int64
	var b6, eG, eH, eI, O, eJ, eK, eL, eM, b7, eN, P, eO, eP, eQ, eR int64
	var b8, eS int64
	var eT, b, b9, eU, eV, eW, n, ay, o, ca, cb, cc, eX, p, y, eY int32
	var eZ, e0, az, e1, cd, aA, Q, e2, e3, ce, e4, e5, e6, e7, cf, cg int32
	var aB, R, e8, e9, fa, ch, fb, q, z, fc, fd, fe, aC, ff, ci, aD int32
	var S, fg, fh, cj, fi, fj, fk, fl, r, ck, cl, aE, aF, T, U, V int32
	var fm, cm, fn, cn, fo, fp, aG, aH, co, aI, aJ, cp, fq, cq, s, cr int32
	var fr, cs, fs, ct, ft, cu, cv, aK, W, fu, fv, fw, fx, c, fy, cw int32
	var X, cx, cy, fz, Y, Z, aL, aM, aN, cz, cA, fA, cB, fB, aO, aa int32
	var ab, aP, aQ, aR, cC, cD, fC, fD, aS, fE, cE, fF, aT, cF, cG, cH int32
	var fG, fH, ac, ad, aU, aV, aW, cI, cJ, fI, cK, fJ, aX, ae, aY, h int32
	var i, cL, fK, af, ag, A, cM, cN, B, aZ, cO, cP, a0, cQ, cR, cS int32
	var e, cT, cU, a1, a2, a3, fL, cV, a4, cW, fM, fN, fO, fP, fQ, cX int32
	var cY, cZ, a5, a6, C, ah, a7, fR, fS, c0, t, ai, a8, a9, ba, c1 int32
	var c2, fT, fU, bb, fV, bc, bd, c3, be, fW, bf, bg, c4, c5, c6, c7 int32
	var c8, D, E, F, G, bh, fX, fY, fZ, f0, c9, da, db, f1, dc, dd int32
	var bi, f2, de, u, aj, bj, bk, bl, df, dg, f3, f4, bm, f5, dh, bn int32
	var di, bo, ak, bp, f6, f, dj, v, al, bq, br, bs, dk, dl, f7, f8 int32
	var bt, f9 int32
	var ga, gb, gc, bu, bv, bw, dm, bx, dn, by, do, am, g, w, gd, ge float64
	var an, x, d, gf, gg, gh, j, gi, gj, dp, gk, gl, gm, gn, ao, gp float64
	var gq, gr, gs float64
	_, _, _, _, _, _ = eZ, e4, e7, fd, fi, fl
	bz = 0
	eT = m.G0
	b = eT - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = base.I32_wrap_i64(bA)
	switch b9 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6:
		goto p
	case 7:
		goto O
	default:
	}
	if b9 == 67 {
		J = bA
		goto g
	}
p:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dq&4294967167 != 67 {
		goto P
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ds
Q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dv
	if base.I32_wrap_i64(ap) != 195 {
		J = ap
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(gb)
	o = *(*int32)(unsafe.Add(a, uint32(n+ay)))
	ca = o << 1
	cb = ca + 6
	if uint32(cb) < 8193 {
		goto R
	}
	cc = 67
	eX = m.G0
	p = eX - 32
	m.G0 = p
	y = cb
q:
	eY = *(*int32)(unsafe.Add(a, _consts[65]))
	if eY != 0 {
		goto S
	}
	Fn3698(m)
	a = m.M
	goto q
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s&-129 == 67 {
		goto c
	}
	if s < 6 {
		goto c
	}
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gc) != cr) == cr {
		goto c
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dJ
	Fn1802(m, b+960, b+688, b+672)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if k == 1 {
		goto h
	}
	if base.I32_wrap_i64(k) != 6 {
		goto T
	}
	cs = base.I32_trunc_sat_f64_u(bu)
	if cs != 79624 {
		ct = cs
		goto r
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	Fn1755(m, l0, b+96, b+80, b+64)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
i:
	m.G0 = b + 976
	return
O:
	ga = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ga) != 0 {
		goto p
	}
	Fn3694(m, 42, 51752)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3694(m, 42, 51752)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn1506(m, b+960, b+704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto Q
j:
	*(*int32)(unsafe.Add(a, uint32(n+r))) = o
	if o == 0 {
		goto s
	}
	ck = o & 3
	if uint32(o) < 4 {
		aH = 0
		goto U
	}
	cl = 0
	aE = r
	aF = ay
V:
	T = n + aE
	U = 4
	V = n + aF
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	*(*uint16)(unsafe.Add(a, uint32(T+U))) = uint16(fm)
	cm = 6
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	*(*uint16)(unsafe.Add(a, uint32(T+cm))) = uint16(fn)
	cn = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(V+cm))))
	*(*uint16)(unsafe.Add(a, uint32(T+cn))) = uint16(fo)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	*(*uint16)(unsafe.Add(a, uint32(T+10))) = uint16(fp)
	aG = cl + U
	if o&-4 != aG {
		cl = aG
		aE = aE + cn
		aF = aF + U
		goto V
	}
	if ck == 0 {
		goto s
	}
	aH = aG
U:
	co = 4
	aI = aH + ay + n + co
	aJ = r + aH<<1 + n + co
	cp = ck
W:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fq)
	cq = cp + -1
	if cq != 0 {
		aI = aI + 1
		aJ = aJ + 2
		cp = cq
		goto W
	}
s:
	bT = 67
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bT
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(r)
	J = bT
	goto g
R:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ca+13)>>3))+uint32(_consts[68]))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[17]))))
	aB = cf * 12
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	if uint32(e8) <= uint32(R) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18]))) = R + cg
	e9 = *(*int32)(unsafe.Add(a, _consts[20]))
	fa = 67
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(R)>>4)))) = uint8(fa)
	r = R
	goto j
Y:
	r = ce
	goto j
Z:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = e5
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	dA = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dA) >> 20)
	e6 = *(*int32)(unsafe.Add(a, _consts[71]))
	e7 = Fn3668(m, e6, 33562026, p)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[18]))) = Q + cd
	e3 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(Q)>>4)))) = uint8(cc)
	ce = Q
	goto t
S:
	eZ = 0
	dw = *(*int64)(unsafe.Add(a, _consts[72]))
	dx = *(*int64)(unsafe.Add(a, _consts[73]))
	bB = dw + dx
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	dy = *(*int64)(unsafe.Add(a, _consts[75]))
	if dy < 51 {
		as = aq
		goto ab
	}
	dz = *(*int64)(unsafe.Add(a, _consts[76]))
	bC = dz << 1
	bD = 134217728
	if bC < bD {
		goto ac
	}
	ar = bD
ad:
	if aq < ar {
		goto ae
	}
	bE = aq
af:
	as = bE
ab:
	bF = 134217728
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(bG) < uint64(bF) {
		goto ag
	}
	H = 0
ah:
	bH = 1048576
	if uint64(bH) < uint64(H) {
		goto ai
	}
	bI = bH
aj:
	if uint64(H) < uint64(as) {
		goto ak
	}
	bJ = as
al:
	if bB < bJ {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn3717(m, bB)
	a = m.M
am:
	if uint32(y) < 8193 {
		goto an
	}
	e0 = Fn3718(m, y, cc)
	a = m.M
	ce = e0
	goto t
ac:
	ar = bC
	goto ad
ae:
	bE = ar
	goto af
ag:
	H = int64(uint64(bF-bG) >> 2)
	goto ah
ai:
	bI = H
	goto aj
ak:
	bJ = bI
	goto al
an:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[68]))))
	e1 = Fn3716(m, az)
	a = m.M
	if e1 == 0 {
		goto Z
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[17]))))
	aA = az * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[18])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	if uint32(e2) <= uint32(Q) {
		y = cd
		goto q
	}
	goto aa
X:
	ch = 67
	fb = m.G0
	q = fb - 32
	m.G0 = q
	z = cg
u:
	fc = *(*int32)(unsafe.Add(a, _consts[65]))
	if fc != 0 {
		goto ao
	}
	Fn3698(m)
	a = m.M
	goto u
ap:
	r = cj
	goto j
aq:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fj
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	dF = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dF) >> 20)
	fk = *(*int32)(unsafe.Add(a, _consts[71]))
	fl = Fn3668(m, fk, 33562026, q)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[18]))) = S + ci
	fh = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(S)>>4)))) = uint8(ch)
	cj = S
	goto v
ao:
	fd = 0
	dB = *(*int64)(unsafe.Add(a, _consts[72]))
	dC = *(*int64)(unsafe.Add(a, _consts[73]))
	bK = dB + dC
	at = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	dD = *(*int64)(unsafe.Add(a, _consts[75]))
	if dD < 51 {
		av = at
		goto as
	}
	dE = *(*int64)(unsafe.Add(a, _consts[76]))
	bL = dE << 1
	bM = 134217728
	if bL < bM {
		goto at
	}
	au = bM
au:
	if at < au {
		goto av
	}
	bN = at
aw:
	av = bN
as:
	bO = 134217728
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	if uint64(bP) < uint64(bO) {
		goto ax
	}
	I = 0
ay:
	bQ = 1048576
	if uint64(bQ) < uint64(I) {
		goto az
	}
	bR = bQ
aA:
	if uint64(I) < uint64(av) {
		goto aB
	}
	bS = av
aC:
	if bK < bS {
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[72])) = 0
	Fn3717(m, bK)
	a = m.M
aD:
	if uint32(z) < 8193 {
		goto aE
	}
	fe = Fn3718(m, z, ch)
	a = m.M
	cj = fe
	goto v
at:
	au = bL
	goto au
av:
	bN = au
	goto aw
ax:
	I = int64(uint64(bO-bP) >> 2)
	goto ay
az:
	bR = I
	goto aA
aB:
	bS = bR
	goto aC
aE:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[68]))))
	ff = Fn3716(m, aC)
	a = m.M
	if ff == 0 {
		goto aq
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[17]))))
	aD = aC * 12
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[18])))
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[19])))
	if uint32(fg) <= uint32(S) {
		z = ci
		goto u
	}
	goto ar
aF:
	Fn3694(m, 42, 51816)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[17]))))
	aK = cu * 12
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[18])))
	fu = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[19])))
	if uint32(fu) <= uint32(W) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[18]))) = W + cv
	fv = *(*int32)(unsafe.Add(a, _consts[20]))
	fw = 72
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(W)>>4)))) = uint8(fw)
	c = W
aH:
	fy = 0
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	X = cw + c
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	cx = c + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, cw+cx, int32(0), int32(32))
	bv = base.F64_convert_i32_u(c)
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bU = aw & 4294967295
	if bU != 0 {
		goto aI
	}
	cy = base.I32_trunc_sat_f64_u(bw)
	if cy == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if cy == 0 {
		goto aK
	}
aL:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	Fn1514(m, b+960, b+656)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
aM:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if 9218868437227405311 < base.I64_reinterpret_f64(dm)&9223372036854775807 {
		am = float64(0)
		goto aN
	}
	bx = base.F64_trunc(dm)
	dn = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(bx, base.F64_mul(base.F64_trunc(base.F64_mul(bx, float64(2.3283064365386963e-10))), dn)), bx)
	if base.F64_lt(by, float64(0)) != 0 {
		goto aO
	}
	do = by
aP:
	am = do
aN:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = am
	if s != 0 {
		w = am
		goto w
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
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
		goto aQ
	}
	cz = aN
aR:
	cA = (cz - Y) << 3
	if cA == 0 {
		goto aS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cB = 0
	base.MemoryFill(m, Z+fA+cB, cB, cA)
aS:
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = fB
x:
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	goto i
h:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn2469(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto i
r:
	if k != 7 {
		goto h
	}
	if ct == 0 {
		goto c
	}
	goto h
T:
	if k == 0 {
		goto c
	}
	ct = base.I32_trunc_sat_f64_u(bu)
	goto r
aG:
	fx = Fn3696(m, cv, 72)
	a = m.M
	c = fx
	goto aH
y:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d7
	if base.F64_ne(w, float64(0)) != 0 {
		goto aT
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = ad + c
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aV) <= uint32(ac) {
		aX = ad
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(aW) <= uint32(ac) {
		aX = ad
		goto z
	}
	if uint32(aV) < uint32(aW) {
		goto aU
	}
	cI = aW
aV:
	cJ = (cI - ac) << 3
	if cJ == 0 {
		goto aW
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cK = 0
	base.MemoryFill(m, ad+fI+cK, cK, cJ)
aW:
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = fJ
z:
	*(*int32)(unsafe.Add(a, uint32(aX+c))) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aX:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
	Fn1506(m, b+960, b+640)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto y
l:
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	fG = *(*int32)(unsafe.Add(a, uint32(cH+c)+4))
	*(*int64)(unsafe.Add(a, uint32(cH+fG))) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto i
m:
	ax = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
aY:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aZ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a0:
	ax = base.I64_extend_i32_u(cG) | -2212217395085312
	goto l
a1:
	bW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bW) {
		goto a2
	}
	bX = bW
a3:
	ax = bX
	goto l
w:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1&4294967167 != 67 {
		goto aX
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	goto y
k:
	aa = 1
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = ab + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(aa) {
		aS = ab
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(aa) {
		aS = ab
		goto B
	}
	if uint32(aQ) < uint32(aR) {
		goto a4
	}
	cC = aR
a5:
	cD = (cC - aa) << 3
	if cD == 0 {
		goto a6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, ab+fC+8, int32(0), cD)
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = fD
B:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = aa
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = J + -1
	if 3 < uint64(bV) {
		goto m
	}
	switch base.I32_wrap_i64(bV) {
	default:
		goto a1
	case 1, 2:
		goto m
	case 3:
		goto aY
	}
C:
	w = float64(4.294967295e+09)
	goto w
aJ:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s == 0 {
		goto k
	}
	goto C
aK:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s != 0 {
		goto C
	}
	goto k
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if bU != 1 {
		goto aL
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dY
	goto aM
aO:
	do = base.F64_add(by, dn)
	goto aP
aQ:
	cz = aM
	goto aR
a4:
	cC = aQ
	goto a5
a2:
	bX = 9221120237041090560
	goto a3
A:
	fE = 0
	cE = Fn3674(m, fE, 4)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = cE + fF
	bY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(g, float64(0))
	if uint64(bY) < 4294967296 {
		goto a7
	}
	cF = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cF
	cG = cE
	goto a0
a7:
	cF = 1
	goto a8
aT:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = ae + base.I32_trunc_sat_f64_u(gd)
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = ae + base.I32_trunc_sat_f64_u(ge)
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL != -1 {
		e = cL
		goto D
	}
	an = float64(0)
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+(fK-af)+-4)))
	if ag < 0 {
		d = an
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= A {
		goto a9
	}
	B = 1
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aZ {
		goto ba
	}
	if ag < af {
		d = an
		goto e
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(B)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto E
	}
	a0 = base.I32_trunc_sat_f64_s(x)
bb:
	if a0 < 0 {
		d = an
		goto e
	}
	cQ = a0
bc:
	d = base.F64_convert_i32_u(cQ)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto F
	}
	e = base.I32_trunc_sat_f64_s(d)
D:
	switch e {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if e <= h {
		goto bf
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ez
	Fn3779(m, b+960, c, b+112)
	a = m.M
	gm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gm)
b:
	dj = 0
	if dj < f {
		goto bg
	}
	v = dj
bh:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = al + c
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(br) <= uint32(v) {
		bt = al
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(bs) <= uint32(v) {
		bt = al
		goto G
	}
	if uint32(br) < uint32(bs) {
		goto bi
	}
	dk = bs
bj:
	dl = (dk - v) << 3
	if dl == 0 {
		goto bk
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	base.MemoryFill(m, al+f7+v<<3, int32(0), dl)
bk:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = f8
G:
	*(*int32)(unsafe.Add(a, uint32(bt+c))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aU:
	cI = aV
	goto aV
a9:
	if !(85 <= uint32(A)) {
		B = 2
		goto n
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto n
	}
	if A == 90 {
		goto bl
	}
	cM = 8
bm:
	if A == 89 {
		goto bn
	}
	cN = cM
bo:
	B = cN
	goto n
bl:
	cM = 4
	goto bm
bn:
	cN = 2
	goto bo
E:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bp
	}
	cO = 2147483647
bq:
	if base.F64_ne(x, x) != 0 {
		goto br
	}
	cP = cO
bs:
	a0 = cP
	goto bb
ba:
	if aZ*B+af <= ag {
		cQ = aZ
		goto bc
	}
	d = an
	goto e
bp:
	cO = -2147483648
	goto bq
br:
	cP = 0
	goto bs
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bt
	}
	cR = 2147483647
bu:
	if base.F64_ne(d, d) != 0 {
		goto bv
	}
	cS = cR
bw:
	e = cS
	goto D
bt:
	cR = -2147483648
	goto bu
bv:
	cS = 0
	goto bw
be:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 67 {
		goto bx
	}
	if cW != 195 {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if fM < 1 {
		goto bz
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(fN)
bA:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto H
	}
	cZ = base.I32_trunc_sat_f64_s(j)
bB:
	if 1 <= h {
		goto bC
	}
	be = 0
	dp = float64(0)
bD:
	if base.F64_gt(w, base.F64_convert_i32_s(be)) == 0 {
		f = be
		goto b
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(h)
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	Fn2165(m, b+960, b+400, b+384, b+368)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	Fn3779(m, b+960, c, b+352)
	a = m.M
	gl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gl)
	goto b
bd:
	cT = 0
	if h < 1 {
		f = cT
		goto b
	}
	if base.F64_gt(w, float64(0)) == 0 {
		f = cT
		goto b
	}
	cU = 0
	a1 = cU
	a2 = cU
bE:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a1)
	a3 = a1 + 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a3)
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	eb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn2165(m, b+960, b+624, b+608, b+592)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gf = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	Fn3779(m, b+960, c, b+576)
	a = m.M
	if h <= a3 {
		goto bF
	}
	cV = a2 + 1
	if cV < a2 {
		goto bG
	}
	a4 = cV
bH:
	if base.F64_gt(w, base.F64_convert_i32_s(a4)) != 0 {
		a1 = a3
		a2 = a4
		goto bE
	}
bF:
	gg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gg)
	goto b
bG:
	a4 = 2147483647
	goto bH
I:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = gh
	goto bA
bx:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ek
	Fn1654(m, b+960, b+560, b+544)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto I
by:
	Fn3694(m, 42, 51816)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eg
	Fn1941(m, b+960, b+528, b+512)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto I
H:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bI
	}
	cX = 2147483647
bJ:
	if base.F64_ne(j, j) != 0 {
		goto bK
	}
	cY = cX
bL:
	cZ = cY
	goto bB
bI:
	cX = -2147483648
	goto bJ
bK:
	cY = 0
	goto bL
bC:
	a5 = 0
	a6 = aY + 4
	C = a5
	ah = a5
	a7 = a5
bM:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cZ != fR {
		bc = C
		bd = a7
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(C)
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	fS = Fn3799(m, b+496, b+480)
	a = m.M
	if 1 < uint32(fS) {
		goto bN
	}
	c0 = 0
	if c0 < C {
		goto bO
	}
	t = c0
bP:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = ai + c
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(a9) <= uint32(t) {
		bb = ai
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(ba) <= uint32(t) {
		bb = ai
		goto K
	}
	if uint32(a9) < uint32(ba) {
		goto bQ
	}
	c1 = ba
bR:
	c2 = (c1 - t) << 3
	if c2 == 0 {
		goto bS
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	base.MemoryFill(m, ai+fT+t<<3, int32(0), c2)
bS:
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = fU
K:
	*(*int32)(unsafe.Add(a, uint32(bb+c))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
bT:
	be = bc
	dp = base.F64_convert_i32_s(bd)
	goto bD
J:
	c3 = ah + 1
	if c3 < h {
		a6 = a6 + 2
		C = bc
		ah = c3
		a7 = bd
		goto bM
	}
	goto bT
bN:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ah)
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	er = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	Fn2165(m, b+960, b+464, b+448, b+432)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	Fn3779(m, b+960, c, b+416)
	a = m.M
	gj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bc = base.I32_trunc_sat_f64_s(gj)
	bd = ah + 1
	goto J
bO:
	t = C
	goto bP
bQ:
	c1 = a9
	goto bR
bf:
	bf = 0
	bg = h - e
	if bg < bf {
		ak = bf
		bp = bf
		goto o
	}
	c4 = 1
	if c4 < e {
		goto bU
	}
	c5 = c4
bV:
	c6 = 4
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = c7
	E = c7
bW:
	F = E
bX:
	if 1 <= e {
		goto bY
	}
	bi = E
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(D)
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	eG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	f2 = Fn3799(m, b+272, b+256)
	a = m.M
	if 1 < uint32(f2) {
		goto b0
	}
	de = 0
	if de < D {
		goto b1
	}
	u = de
b2:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = aj + c
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bk) <= uint32(u) {
		bm = aj
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(bl) <= uint32(u) {
		bm = aj
		goto L
	}
	if uint32(bk) < uint32(bl) {
		goto b3
	}
	df = bl
b4:
	dg = (df - u) << 3
	if dg == 0 {
		goto b5
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	base.MemoryFill(m, aj+f3+u<<3, int32(0), dg)
b5:
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = f4
L:
	*(*int32)(unsafe.Add(a, uint32(bm+c))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
o:
	if base.F64_gt(w, base.F64_convert_i32_s(ak)) == 0 {
		f = ak
		goto b
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	eR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	Fn2165(m, b+960, b+176, b+160, b+144)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eS
	Fn3779(m, b+960, c, b+128)
	a = m.M
	gs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gs)
	goto b
bU:
	c5 = e
	goto bV
b6:
	ak = D
	bp = E
	goto o
f:
	di = F + 1
	if di < F {
		goto b7
	}
	bo = di
b8:
	if bo <= bg {
		F = bo
		goto bX
	}
	goto b6
bY:
	if base.B2i32(c8|128 == 195) == 0 {
		goto aF
	}
	G = 0
	bh = aY + c6 + F<<1
b9:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if c8 != 195 {
		goto ca
	}
	b3 = 1
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= G {
		l = b3
		ao = math.Float64frombits(uint64(0x7ff8000000000000))
		goto M
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c6+G))))
	l = b3
	ao = base.F64_convert_i32_u(fZ)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ao
	c9 = fX & 65535
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(c9)
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	eE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eF
	da = Fn3801(m, b+304, b+288)
	a = m.M
	if da != 2 {
		dc = da
		goto cb
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if c9 != 0 {
		goto f
	}
	db = base.I32_trunc_sat_f64_u(ao)
	if db == 0 {
		goto cc
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae+db)))
	dc = base.B2i32(f1 == 0)
cb:
	if dc == 0 {
		goto f
	}
cc:
	dd = G + 1
	if c5 != dd {
		G = dd
		bh = bh + 2
		goto b9
	}
	bi = F
	goto bZ
ca:
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(G)
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eA
	Fn1654(m, b+960, b+336, b+320)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = eD
	ao = gn
	goto M
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bv
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bi)
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	eM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn2165(m, b+960, b+240, b+224, b+208)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn3779(m, b+960, c, b+192)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dh = base.I32_trunc_sat_f64_s(gq)
	bn = bi + e
	if bn <= bg {
		D = dh
		E = bn
		goto bW
	}
	ak = dh
	bp = bn
	goto o
b1:
	u = D
	goto b2
b3:
	df = bk
	goto b4
b7:
	bo = 2147483647
	goto b8
bg:
	v = f
	goto bh
bi:
	dk = br
	goto bj
}
func Fn1656(m *base.Module, l0 int32, l1 int32) {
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[77]))))
	if av == eC {
		goto au
	}
	dE = a1
av:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[78]))))
	if X == eD {
		goto aw
	}
	dF = a1
ax:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[79]))))
	if eE == T {
		goto ay
	}
	a2 = a1
az:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[80]))))
	if av == eF {
		goto aA
	}
	dG = a2
aB:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[81]))))
	if X == eG {
		goto aC
	}
	dH = a2
aD:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[82]))))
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
	Fn1651(m, b+352, b+192, b+176, b+160)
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
	Fn2232(m, b+352, b+144, b+128, b+112, b+96)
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
	Fn1631(m, l0, b+16)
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
	Fn1523(m, b+352, b+80)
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
	Fn1523(m, b+336, b+64)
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
	Fn1523(m, b+352, b+48)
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
	Fn1523(m, b+336, b+32)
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
	Fn1631(m, l0, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto c
	}
	goto b
cA:
	e4 = Fn3689(m, aj, 0)
	a = m.M
	d9 = base.F64_sub(aj, e4)
	goto cB
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, bC, b, P, aE, Q, R, aF, bD, aG, aH, ad, S, bE, bF, bG int32
	var bH, i, aI, aJ, T, aK, aL, v, U, ae, af, ag, aM, aN, bI, bJ int32
	var ah, c, h, ai, aj, j, ak, k, J, bK, V, aO, w, al, bL, bM int32
	var bN, aP, bO, aQ, am, aR, x, an, bP, bQ, bR, aS, bS, bT, bU, bV int32
	var K, ao, y, ap, aT, z, bW, bX, bY, aU, bZ, b0, aV, aW, e, f int32
	var g, b1, aX, A, aq, b2, b3, b4, aY, b5, b6, aZ, B, b7, b8, b9 int32
	var a0, ca, cb, cc, cd, a1, C, ar, ce, cf, cg, a2, ch, a3, D, ci int32
	var cj, ck, a4, cl, a5, a6, a7, a8, W, as, at, cm, a9, ba, bb, bc int32
	var X, au, av, cn, E, L, l, Y, N, F, O, bd, G, co, cp, cq int32
	var be, cr, bf, Z, bg, cs, bh, bi int32
	var d, n, bj, ct, cu, cv, bk, cw, cx, cy, cz, o, bl, cA, cB, cC int64
	var bm, cD, cE, aa, cF, cG, cH, cI, cJ, cK, cL, cM, p, bn, cN, cO int64
	var cP, bo, cQ, cR, cS, cT, cU, cV, bp, cW, cX, cY, cZ, c0, c1, c2 int64
	var q, bq, c3, c4, c5, c6, c7, br, c8, c9, da, db, r, bs, dc, dd int64
	var de, df, dg, bt, dh, di, ab, dj, dk, dl, dm, dn, do, bu, dp, dq int64
	var s, dr, ds, dt, du, bv, dv, dw, t, dx, dy, dz, dA, dB, dC, bw int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, bx, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, by, dX, dY, u, dZ, d0, d1, d2, bz, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bA int64
	var aw, ef, ax, eg, eh, ei, ay, az, bB, ej, H, ek, I, el, aA, em float64
	var aB, en, eo, aC, aD, ep float64
	_, _, _ = bK, b1, b6
	ac = 0
	d = 0
	bC = m.G0
	b = bC - 896
	m.G0 = b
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
	if ac < l2 {
		goto J
	}
	P = ac
K:
	aE = 4
	if aE < P {
		goto L
	}
	Q = aE
M:
	if 16777217 <= P {
		goto N
	}
	R = Q << 3
	aF = R + 16
	if uint32(aF) < 8193 {
		goto O
	}
	bD = Fn3696(m, aF, 72)
	a = m.M
	i = bD
u:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aJ + i
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	aK = i + 16
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(T))) = ac
	if R == aI {
		goto P
	}
	base.MemoryFill(m, aJ+aK, int32(0), R)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(i)
	aL = 0
	if aL < l2 {
		goto Q
	}
	v = aL
R:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = U + i
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(af) <= uint32(v) {
		ah = U
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(ag) <= uint32(v) {
		ah = U
		goto v
	}
	if uint32(af) < uint32(ag) {
		goto S
	}
	aM = ag
T:
	aN = (aM - v) << 3
	if aN == 0 {
		goto U
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	base.MemoryFill(m, U+bI+v<<3, int32(0), aN)
U:
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = bJ
v:
	*(*int32)(unsafe.Add(a, uint32(ah+i))) = v
	if l2 < 2 {
		goto V
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = c + i
	ai = 1
W:
	aj = ai << 1
	j = 0
X:
	ak = j + ai
	if ak < l2 {
		goto Y
	}
	k = l2
Z:
	J = j + aj
	bK = base.B2i32(J < l2)
	if J < l2 {
		goto aa
	}
	V = l2
ab:
	if k == V {
		goto b
	}
	aw = base.F64_convert_i32_s(k)
	if -1 < k {
		w = k
		goto ac
	}
	if base.F64_gt(aw, float64(0)) != 0 {
		goto ad
	}
	aO = 0
ae:
	w = aO
ac:
	if 2147483646 < uint32(w) {
		goto w
	}
	if base.F64_ne(aw, base.F64_convert_i32_u(w)) != 0 {
		goto w
	}
	ef = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = c + base.I32_trunc_sat_f64_u(ef)
	bL = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bL) <= uint32(w) {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(bM) <= uint32(w) {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bN+w<<3)))
	if n == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
d:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cx
ag:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cz
	aQ = -1
	am = k + aQ
	ax = base.F64_convert_i32_s(am)
	if aQ < am {
		x = am
		goto ah
	}
	if base.F64_gt(ax, float64(0)) != 0 {
		goto ai
	}
	aR = 0
aj:
	x = aR
ah:
	if 2147483646 < uint32(x) {
		goto x
	}
	if base.F64_ne(ax, base.F64_convert_i32_u(x)) != 0 {
		goto x
	}
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = c + base.I32_trunc_sat_f64_u(eg)
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(bP) <= uint32(x) {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(bQ) <= uint32(x) {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bR+x<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = o
f:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cE
al:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if bT == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bU == 0 {
		goto am
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	cH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	Fn2469(m, b+880, b+560, b+544, b+528, b+512)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_lt(eh, float64(0)) == 0 {
		goto b
	}
am:
	K = k - j
	if 1 <= K {
		goto an
	}
	Y = j
	N = 0
g:
	if K <= N {
		goto b
	}
	F = Y
	O = N
ao:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = by
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dY
	aC = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aC
	aD = base.F64_convert_i32_s(O)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aD
	if -1 < O {
		G = O
		goto ap
	}
	if base.F64_gt(aD, float64(0)) != 0 {
		goto aq
	}
	bd = 0
ar:
	G = bd
ap:
	if 2147483646 < uint32(G) {
		goto y
	}
	if base.F64_ne(aD, base.F64_convert_i32_u(G)) != 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(co) <= uint32(G) {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(cp) <= uint32(G) {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+cq+G<<3)))
	if u == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(u) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
i:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d4
at:
	ep = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if -1 < F {
		Z = F
		goto au
	}
	if base.F64_gt(aC, float64(0)) != 0 {
		goto av
	}
	bf = 0
aw:
	Z = bf
au:
	bg = F + 1
	if 2147483646 < uint32(Z) {
		goto z
	}
	if base.F64_ne(aC, base.F64_convert_i32_u(Z)) != 0 {
		goto z
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = d6
	Fn3771(m, base.I32_trunc_sat_f64_u(ep), Z, b)
	a = m.M
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d8
ax:
	if bg < F {
		goto ay
	}
	bh = bg
az:
	bi = O + 1
	if bi < K {
		F = bh
		O = bi
		goto ao
	}
b:
	if J < l2 {
		j = J
		goto X
	}
	if aj < l2 {
		ai = aj
		goto W
	}
V:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 896
	return
J:
	P = l2
	goto K
L:
	Q = P
	goto M
N:
	Fn3764(m, base.I64_extend_i32_u(Q))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+23)>>3))+uint32(_consts[68]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[17]))))
	ad = aG * 12
	S = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18])))
	bE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	if !(uint32(bE) <= uint32(S)) {
		*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[18]))) = S + aH
		bF = *(*int32)(unsafe.Add(a, _consts[20]))
		bG = 72
		*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(S)>>4)))) = uint8(bG)
		i = S
		goto u
	}
	bH = Fn3696(m, aH, 72)
	a = m.M
	i = bH
	goto u
Q:
	v = l2
	goto R
S:
	aM = af
	goto T
Y:
	k = ak
	goto Z
aa:
	V = J
	goto ab
ad:
	aO = -1
	goto ae
c:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bk
	goto d
w:
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aw
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	Fn1759(m, b+832, b+624, b+608)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ag
af:
	if n&4398046511104 != 0 {
		aP = b + 880
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
a:
	return
ai:
	aR = -1
	goto aj
e:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	goto f
x:
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ax
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	Fn1759(m, b+800, b+592, b+576)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto al
ak:
	if o&4398046511104 != 0 {
		aS = b + 880
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
an:
	ei = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = c + base.I32_trunc_sat_f64_u(ei)
	ay = float64(0)
	y = 0
aA:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cM
	ap = j + y
	az = base.F64_convert_i32_s(ap)
	if -1 < ap {
		z = ap
		goto aB
	}
	if base.F64_gt(az, float64(0)) != 0 {
		goto aC
	}
	aT = 0
aD:
	z = aT
aB:
	if 2147483646 < uint32(z) {
		goto A
	}
	if base.F64_ne(az, base.F64_convert_i32_u(z)) != 0 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(bW) <= uint32(z) {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bX) <= uint32(z) {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+bY+z<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = p
k:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cR
aF:
	bB = base.F64_convert_i32_u(y)
	if y == 2147483647 {
		goto B
	}
	if base.F64_ne(bB, ay) != 0 {
		goto B
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cT
	ej = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn3771(m, base.I32_trunc_sat_f64_u(ej), y, b+416)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cV
aG:
	aV = y + 1
	if aV < K {
		ay = base.F64_add(ay, float64(1))
		y = aV
		goto aA
	}
	aW = 0
	if V <= ak {
		Y = j
		N = aW
		goto g
	}
	e = k
	f = aW
	g = j
aH:
	H = base.F64_convert_i32_s(e)
	b1 = base.B2i32(-1 < e)
	if -1 < e {
		A = e
		goto aI
	}
	if base.F64_gt(H, float64(0)) != 0 {
		goto aJ
	}
	aX = 0
aK:
	A = aX
aI:
	if 2147483646 < uint32(A) {
		goto C
	}
	if base.F64_ne(H, base.F64_convert_i32_u(A)) != 0 {
		goto C
	}
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = c + base.I32_trunc_sat_f64_u(ek)
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(b2) <= uint32(A) {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(b3) <= uint32(A) {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+b4+A<<3)))
	if q == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(q) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q
m:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c9
aM:
	da = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = db
	I = base.F64_convert_i32_s(f)
	b6 = base.B2i32(-1 < f)
	if -1 < f {
		B = f
		goto aN
	}
	if base.F64_gt(I, float64(0)) != 0 {
		goto aO
	}
	aZ = 0
aP:
	B = aZ
aN:
	if 2147483646 < uint32(B) {
		goto D
	}
	if base.F64_ne(I, base.F64_convert_i32_u(B)) != 0 {
		goto D
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(b7) <= uint32(B) {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(b8) <= uint32(B) {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+b9+B<<3)))
	if r == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(r) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = r
o:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = di
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if cb == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if cc == 0 {
		goto aS
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	dl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = do
	Fn2469(m, b+880, b+336, b+320, b+304, b+288)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_lt(el, float64(0)) == 0 {
		goto E
	}
aS:
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = H
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dq
	aA = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aA
	if -1 < e {
		C = e
		goto aT
	}
	if base.F64_gt(H, float64(0)) != 0 {
		goto aU
	}
	a1 = 0
aV:
	C = a1
aT:
	if 2147483646 < uint32(C) {
		goto F
	}
	if base.F64_ne(H, base.F64_convert_i32_u(C)) != 0 {
		goto F
	}
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = c + base.I32_trunc_sat_f64_u(em)
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(ce) <= uint32(C) {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(cf) <= uint32(C) {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+cg+C<<3)))
	if s == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(s) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = s
q:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dO
aX:
	a9 = 1
	ba = e + a9
	bb = g + a9
	eo = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if -1 < g {
		X = g
		goto aY
	}
	if base.F64_gt(aA, float64(0)) != 0 {
		goto aZ
	}
	bc = 0
a0:
	X = bc
aY:
	if ba < e {
		goto a1
	}
	au = ba
a2:
	if bb < g {
		goto a3
	}
	av = bb
a4:
	if 2147483646 < uint32(X) {
		goto G
	}
	if base.F64_ne(aA, base.F64_convert_i32_u(X)) != 0 {
		goto G
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dQ
	Fn3771(m, base.I32_trunc_sat_f64_u(eo), X, b+192)
	a = m.M
	E = av
	L = au
	l = f
r:
	if K <= l {
		Y = E
		N = l
		goto g
	}
	if L < V {
		e = L
		f = l
		g = E
		goto aH
	}
	Y = E
	N = l
	goto g
aC:
	aT = -1
	goto aD
j:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bo
	goto k
A:
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bn
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = az
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	Fn1759(m, b+816, b+496, b+480)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto aF
aE:
	if p&4398046511104 != 0 {
		aU = b + 880
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
B:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bB
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	cW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	cY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c0
	Fn1764(m, b+880, b+464, b+448, b+432)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c2
	goto aG
aJ:
	aX = -1
	goto aK
l:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = br
	goto m
C:
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = H
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c3
	Fn1759(m, b+880, b+400, b+384)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c7
	goto aM
aL:
	if q&4398046511104 != 0 {
		aY = b + 880
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto m
aO:
	aZ = -1
	goto aP
n:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bt
	goto o
D:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = I
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	dc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	de = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = de
	Fn1759(m, b+880, b+368, b+352)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dg
	goto aR
aQ:
	if r&4398046511104 != 0 {
		a0 = b + 880
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto o
p:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bx
	goto q
E:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = I
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dw
	aB = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aB
	if -1 < f {
		D = f
		goto a5
	}
	if base.F64_gt(I, float64(0)) != 0 {
		goto a6
	}
	a3 = 0
a7:
	D = a3
a5:
	if 2147483646 < uint32(D) {
		goto H
	}
	if base.F64_ne(I, base.F64_convert_i32_u(D)) != 0 {
		goto H
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ci) <= uint32(D) {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(cj) <= uint32(D) {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+ck+D<<3)))
	if t == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(t) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = t
t:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dE
a9:
	a5 = 1
	a6 = f + a5
	a7 = g + a5
	en = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if -1 < g {
		W = g
		goto ba
	}
	if base.F64_gt(aB, float64(0)) != 0 {
		goto bb
	}
	a8 = 0
bc:
	W = a8
ba:
	if a6 < f {
		goto bd
	}
	as = a6
be:
	if a7 < g {
		goto bf
	}
	at = a7
bg:
	if 2147483646 < uint32(W) {
		goto I
	}
	if base.F64_ne(aB, base.F64_convert_i32_u(W)) != 0 {
		goto I
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	Fn3771(m, base.I32_trunc_sat_f64_u(en), W, b+96)
	a = m.M
	E = at
	L = e
	l = as
	goto r
aU:
	a1 = -1
	goto aV
F:
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = du
	Fn1759(m, b+736, b+272, b+256)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto aX
aW:
	if s&4398046511104 != 0 {
		a2 = b + 880
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto q
a6:
	a3 = -1
	goto a7
s:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bw
	goto t
H:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	Fn1759(m, b+880, b+176, b+160)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dC
	goto a9
a8:
	if t&4398046511104 != 0 {
		a4 = b + 880
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto t
bb:
	a8 = -1
	goto bc
bd:
	as = 2147483647
	goto be
bf:
	at = 2147483647
	goto bg
I:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	Fn1764(m, b+880, b+144, b+128, b+112)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	E = at
	L = e
	l = as
	goto r
aZ:
	bc = -1
	goto a0
a1:
	au = 2147483647
	goto a2
a3:
	av = 2147483647
	goto a4
G:
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	Fn1764(m, b+880, b+240, b+224, b+208)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	E = av
	L = au
	l = f
	goto r
aq:
	bd = -1
	goto ar
h:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bz
	goto i
y:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d2
	Fn1759(m, b+784, b+80, b+64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto at
as:
	if u&4398046511104 != 0 {
		be = b + 880
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
av:
	bf = -1
	goto aw
z:
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	Fn1764(m, b+768, b+48, b+32, b+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ax
ay:
	bh = 2147483647
	goto az
}
func Fn2265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var ax, a, ay, az, aA, l, aB, t, aC, aD, o, d, u, p, aE, aF int32
	var aG, v, aH, aI, w, x, e, y, q, aJ, aK, aL, z, aM, aN, aO int32
	var aP, r, aQ, aR, aS, aT, A, aU, aV, aW, aX, aY, B, aZ, a0, a1 int32
	var C, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, f int32
	var c, be, bf, bg, bh, bi, D, bj, bk, E, bl, g, bm, bn, bo, bp int64
	var F, G, bq, H, br, bs, bt, bu, h, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, I, J, bO, K int64
	var bP, bQ, bR, bS, bT, L, bU, bV, N, O, P, Q, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, R, S, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, T, co, cp, U, i, V int64
	var W, X, Y, cq, cr, cs, ct, Z, cu, cv, cw, cx, aa, j, ab, ac int64
	var ad, ae, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, af, c8, c9, ag, k, ah, ai, aj, ak, da int64
	var db, dc, dd int64
	var al, s, de, n, df, am, an, ao, ap, aq, ar, as, at, au, av, aw float64
	_ = a1
	ax = m.G0
	a = ax - 3616
	m.G0 = a
	if 33030144 <= uint32(a+1552) {
		goto j
	}
	ay = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ay-(a+1552)) < 131073 {
		goto j
	}
	Fn1427(m, a+1552)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	be = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bf
	bg = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bg
	bh = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bh
	Fn1759(m, a+1520, a+1056, a+1040)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bi
	D = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = D
	al = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	l = base.I32_wrap_i64(D)
	switch l {
	case 0:
		goto u
	default:
	case 7:
		goto v
	}
k:
	if l == 33 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 2
	a1 = base.B2i32(l != 6)
	if l != 6 {
		goto x
	}
	ar = float64(0)
y:
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = ar
	if l != 6 {
		goto l
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ct
	Fn1927(m, a+1296, a+448)
	b = m.M
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(Z+-1) {
		goto z
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto m
	}
n:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c3
	Fn2464(m, a+1504, a+336, a+320, a+304)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
A:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c5
B:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c7
	Fn2264(m, a+3600, a+176)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if 1 < uint64(af+-1) {
		goto C
	}
	av = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto o
	}
	f = a + 1520
b:
	dc = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dd
	m.G0 = a + 3616
	return
a:
	return
p:
	bj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bk
	aB = Fn3786(m, a+1024, 2856, 6)
	b = m.M
	if aB != 0 {
		goto D
	}
	t = 401664
E:
	aC = Fn3774(m, t)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(aC)
	E = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = E
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bl
	aD = 0
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	d = aD
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	s = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = s
	if base.F64_ne(s, s) != 0 {
		goto G
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	u = base.I32_trunc_sat_f64_u(de)
	p = o + u
	aE = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(aE) <= uint32(d) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aF) <= uint32(d) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(b, uint32(p)+4))
	g = *(*int64)(unsafe.Add(b, uint32(o+aG+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto H
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = g
e:
	G = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = G
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bq
	if base.I32_wrap_i64(G) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(u)
	H = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = H
	br = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = br
	Fn2157(m, a+1488, a+912, d)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
I:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bt
J:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if w != 72 {
		goto K
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if bu != 1 {
		goto f
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(n)
L:
	if 2147483646 < uint32(e) {
		goto r
	}
	if base.F64_ne(n, base.F64_convert_i32_u(e)) != 0 {
		goto r
	}
	df = *(*float64)(unsafe.Add(b, uint32(l1)))
	y = base.I32_trunc_sat_f64_u(df)
	q = o + y
	aJ = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aJ) <= uint32(e) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aK) <= uint32(e) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(q)+4))
	h = *(*int64)(unsafe.Add(b, uint32(o+aL+e<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = h
h:
	J = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = J
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bO
	if base.I32_wrap_i64(J) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(y)
	K = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = K
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bP
	Fn2157(m, a+1472, a+800, e)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
N:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bR
i:
	r = *(*int32)(unsafe.Add(b, uint32(a)+1496))
	if r == 33 {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 2
	aQ = base.B2i32(r == 6)
	if r == 6 {
		goto P
	}
	am = float64(0)
Q:
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = am
	if aQ == 0 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bT
	Fn1927(m, a+1152, a+784)
	b = m.M
	L = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if 1 < uint64(L+-1) {
		goto R
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+1152))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto s
	}
t:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ch
	Fn2475(m, a+3600, a+688, a+672)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cj
S:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cl
T:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cn
	Fn2264(m, a+3600, a+560)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if 1 < uint64(T+-1) {
		goto U
	}
	ap = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto c
	}
	f = a + 1504
	goto b
u:
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto k
	}
	goto p
v:
	if base.I32_trunc_sat_f64_u(al) == 0 {
		goto p
	}
	goto k
D:
	t = 401632
	goto E
V:
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = U
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = i
	V = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = V
	W = 4690642773051703296
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = i
	Y = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i
	Fn1518(m, a+1136, a+528, a+512, a+496, a+480)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cr
	Fn3692(m, a+464)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = F
	goto e
G:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bp
	Fn2471(m, a+1504, a+944, a+928)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto J
H:
	if g&4398046511104 != 0 {
		v = a + 3600
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = I
	goto h
f:
	bI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bL
	Fn2471(m, a+3600, a+864, a+848)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bN
	goto i
K:
	if w&-129 != 67 {
		goto f
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if bB != 1 {
		goto f
	}
	bC = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bF
	Fn1679(m, a+3600, a+896, a+880)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bH
	goto i
q:
	if base.F64_gt(n, float64(0)) != 0 {
		goto W
	}
	x = 0
X:
	e = x
	goto L
W:
	x = -1
	goto X
r:
	bv = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = by
	Fn2471(m, a+3600, a+832, a+816)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bA
	goto i
M:
	if h&4398046511104 != 0 {
		z = a + 3600
		*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
c:
	B = 1
	if d&B == 0 {
		d = B
		goto F
	}
	goto V
O:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b3
	Fn1896(m, a+1168, a+656)
	b = m.M
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b5
	A = Fn3786(m, a+640, 416128, 8)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_s(A)
	if A == 0 {
		goto c
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = R
	Fn3806(m, a+1408, a+624, 401576, 1720240)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cb
	Fn2464(m, a+3600, a+608, a+592, a+576)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cd
	goto T
P:
	am = float64(1)
	goto Q
s:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = N
	Fn3806(m, a+1456, a+752, 401576, 1710152)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = P
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bZ
	Fn2464(m, a+3600, a+736, a+720, a+704)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = b1
	goto S
R:
	if L == 0 {
		goto t
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bV
	aR = Fn3680(m, a+768)
	b = m.M
	if aR == 0 {
		goto t
	}
	goto s
U:
	if T == 0 {
		f = a + 1504
		goto b
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cp
	aY = Fn3680(m, a+544)
	b = m.M
	if aY != 0 {
		goto c
	}
	f = a + 1504
	goto b
Y:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cN
	Fn3806(m, a+1424, a+256, 401576, 1720168)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cV
	Fn2469(m, a+3600, a+240, a+224, a+208, a+192)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cX
	goto B
m:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cD
	Fn3806(m, a+1472, a+416, 401576, 1710080)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cL
	Fn2469(m, a+1504, a+400, a+384, a+368, a+352)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto A
z:
	if Z == 0 {
		goto n
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cB
	a4 = Fn3680(m, a+432)
	b = m.M
	if a4 == 0 {
		goto n
	}
	goto m
l:
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aa
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = j
	ab = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ab
	ac = 4690641948417982464
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = j
	ae = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	Fn1518(m, a+1376, a+64, a+48, a+32, a+16)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a))) = cz
	Fn3692(m, a)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cv
	Fn1896(m, a+1392, a+288)
	b = m.M
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cx
	C = Fn3786(m, a+272, 416128, 8)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 2
	if C != 0 {
		goto Z
	}
	au = float64(1)
aa:
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = au
	if C != 0 {
		goto Y
	}
	goto l
x:
	ar = float64(1)
	goto y
Z:
	au = float64(0)
	goto aa
o:
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ag
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = k
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ah
	ai = 4690642773051703296
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = k
	ak = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	Fn1518(m, a+1280, a+144, a+128, a+112, a+96)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = db
	Fn3692(m, a+80)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if af == 0 {
		f = a + 1520
		goto b
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c9
	bb = Fn3680(m, a+160)
	b = m.M
	if bb != 0 {
		goto o
	}
	f = a + 1520
	goto b
}
func Fn2326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, b, aB, aC, f, e, aD, aE, aF, aG, aH, aI, aJ, I, s, aK int32
	var J, h, aL, aM, aN, K, aO, aP, aQ, L, i, N, y, aR, aS, aT int32
	var O, aU, aV, aW, aX, P, Q, z, aY, aZ, a0, R, a1, a2, a3, S int32
	var T, A, a4, a5, a6, U, a7, a8, a9, ba, bb, V, j, W, B, bc int32
	var bd, be, X, bf, bg, bh, bi, Y, bj, Z, t, bk, bl, bm, aa, u int32
	var bn, bo int32
	var g, bp, bq, ab, ac, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, k, bJ, bK, bL, bM, ad, ae, bN, af int64
	var bO, bP, bQ, bR, bS, l, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, ag, ah, cb, ai, cc, cd, ce, cf int64
	var cg, n, aj, ak, ch, ci, cj, ck, al, am, cl, cm, cn, co, an, ao int64
	var cp, ap, cq, cr, cs, ct, cu, o, cv, C, aq, cw, ar, as, cx, cy int64
	var at, au, cz, cA, cB, v, cC, cD, cE, cF, cG, av, cH, cI, p, cJ int64
	var D, aw, cK, cL, E, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var d, ax, dE, F, c, dF, dG, dH, dI, ay, dJ, w, dK, q, dL, dM float64
	var az, dN, G, dO, H, x, r, dP float64
	_, _, _ = aD, aE, aQ
	aA = m.G0
	b = aA - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB-(b+1024)) < 131073 {
		goto p
	}
	Fn1427(m, b+1024)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
p:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = base.B2i32(e == 72)
	aE = base.B2i32(e&-129 != 67)
	d = float64(1)
q:
	if e == 72 {
		goto I
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bq
	Fn2465(m, b+3088, b+784)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ax
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ac
	if ab != ac {
		goto J
	}
	if base.F64_lt(d, ax) != 0 {
		goto r
	}
s:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	m.G0 = b + 3104
	return
a:
	return
b:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
	F = base.F64_add(d, float64(-1))
	if base.F64_ge(F, float64(0)) == 0 {
		x = F
		goto e
	}
	c = F
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = c
	aQ = base.B2i32(e != 72)
	if e != 72 {
		goto L
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	i = base.I32_trunc_sat_f64_u(c)
M:
	if 2147483646 < uint32(i) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto u
	}
	dF = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(dF)
	y = f + N
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aR) <= uint32(i) {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aS) <= uint32(i) {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+aT+i<<3)))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = l
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cb
	if base.I32_wrap_i64(ah) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(N)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	cc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cc
	Fn2157(m, b+3088, b+528, i)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
O:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cg
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if P != 72 {
		goto P
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Q = base.I32_trunc_sat_f64_u(dG)
	z = f + Q
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if aY == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aZ == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+a0)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = n
j:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cp
	if base.I32_wrap_i64(ao) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(Q)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	cq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	Fn2157(m, b+944, b+448, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
R:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cs
v:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cu
	S = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if S != 72 {
		goto S
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	T = base.I32_trunc_sat_f64_u(dH)
	A = f + T
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a4 == 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if a5 == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+a6)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto T
	}
	v = 1
	w = base.F64_reinterpret_i64(o)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = w
	cC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if cC != 1 {
		goto x
	}
	if v != 1 {
		goto x
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_gt(dK, w) != 0 {
		goto y
	}
	x = c
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	r = base.F64_add(x, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = r
	if e == 72 {
		goto U
	}
	if e != 0 {
		goto V
	}
	Fn3694(m, 42, 363568)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto z
	}
	h = base.I32_trunc_sat_f64_u(d)
X:
	if 2147483646 < uint32(h) {
		goto A
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aL) <= uint32(h) {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aM) <= uint32(h) {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+aN+h<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = k
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bN
	if base.I32_wrap_i64(ae) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(I)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	bO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bO
	Fn2157(m, b+960, b+640, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
Z:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bQ
	goto b
I:
	dE = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = base.I32_trunc_sat_f64_u(dE)
	s = f + I
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(d, base.F64_convert_i32_u(aK)) != 0 {
		goto W
	}
	goto s
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d
	if e&-129 != 67 {
		goto aa
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	Fn1679(m, b+3088, b+704, b+688)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bA
	goto b
J:
	br = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bu
	aG = Fn3800(m, b+768, b+752)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != -1 {
		goto s
	}
	goto r
aa:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bE
	Fn2471(m, b+3088, b+736, b+720)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bG
	goto b
z:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ab
	}
	J = 0
ac:
	h = J
	goto X
ab:
	J = -1
	goto ac
k:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ad
	goto l
A:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	Fn2471(m, b+976, b+672, b+656)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
Y:
	if k&4398046511104 != 0 {
		K = b + 3088
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
ad:
	x = H
	goto e
f:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ag
	goto g
L:
	if e&-129 != 67 {
		goto ae
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b2
	Fn1679(m, b+3088, b+592, b+576)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b4
	goto h
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto af
	}
	L = 0
ag:
	i = L
	goto M
af:
	L = -1
	goto ag
u:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bW
	Fn2471(m, b+3088, b+560, b+544)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bY
	goto h
N:
	if l&4398046511104 != 0 {
		O = b + 3088
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
ae:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b8
	Fn2471(m, b+3088, b+624, b+608)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ca
	goto h
i:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = an
	goto j
P:
	if P&-129 != 67 {
		goto ah
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ak
	ch = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	Fn1679(m, b+3088, b+480, b+464)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ck
	goto v
Q:
	if n&4398046511104 != 0 {
		R = b + 3088
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
ah:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = am
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	Fn2471(m, b+3088, b+512, b+496)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = co
	goto v
m:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	v = cB
	w = dJ
	goto w
S:
	if S&-129 != 67 {
		goto ai
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = as
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	Fn1679(m, b+3088, b+400, b+384)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto m
c:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(T)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	cw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cw
	Fn2157(m, b+3088, b+368, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto m
T:
	if o&4398046511104 == 0 {
		goto aj
	}
	U = b + 3088
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	dI = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	C = cv
	ay = dI
ak:
	if base.I32_wrap_i64(C) != 0 {
		v = C
		w = ay
		goto w
	}
	goto c
aj:
	C = int64(uint64(o)>>43) & 255
	ay = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto ak
ai:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = au
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	Fn2471(m, b+3088, b+432, b+416)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto m
y:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = av
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c
	q = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = q
	if e != 72 {
		goto al
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto B
	}
	j = base.I32_trunc_sat_f64_u(c)
am:
	if 2147483646 < uint32(j) {
		goto C
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto C
	}
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(dL)
	B = f + W
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bc) <= uint32(j) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bd) <= uint32(j) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = *(*int64)(unsafe.Add(a, uint32(f+be+j<<3)))
	if p == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto an
	}
	E = 1
	G = base.F64_reinterpret_i64(p)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = G
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if Y == 72 {
		goto ao
	}
	if Y != 0 {
		goto ap
	}
	Fn3694(m, 42, 363568)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cG
	ba = Fn3800(m, b+352, b+336)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 1 {
		x = c
		goto e
	}
	goto y
al:
	if e&-129 != 67 {
		goto aq
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cV
	Fn1679(m, b+3088, b+288, b+272)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cX
	goto n
B:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ar
	}
	V = 0
as:
	j = V
	goto am
ar:
	V = -1
	goto as
C:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	Fn2471(m, b+3088, b+256, b+240)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cR
	goto n
d:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(W)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	Fn2157(m, b+3088, b+224, j)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	E = cL
	G = dN
	goto D
an:
	if p&4398046511104 == 0 {
		goto at
	}
	X = b + 3088
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	D = cJ
	az = dM
au:
	if base.I32_wrap_i64(D) != 0 {
		E = D
		G = az
		goto D
	}
	goto d
at:
	D = int64(uint64(p)>>43) & 255
	az = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto au
aq:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	Fn2471(m, b+3088, b+320, b+304)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c3
	goto n
o:
	H = base.F64_add(c, float64(-1))
	if base.F64_ge(H, float64(0)) != 0 {
		c = H
		goto K
	}
	goto ad
ap:
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dh
	Fn1764(m, b+3088, b+144, b+128, b+112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto o
ao:
	dO = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto E
	}
	t = base.I32_trunc_sat_f64_u(q)
av:
	if 2147483646 < uint32(t) {
		goto F
	}
	if base.F64_ne(q, base.F64_convert_i32_u(t)) != 0 {
		goto F
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c5
	Fn3771(m, base.I32_trunc_sat_f64_u(dO), t, b+160)
	a = m.M
	goto o
E:
	if base.F64_gt(q, float64(0)) != 0 {
		goto aw
	}
	Z = 0
ax:
	t = Z
	goto av
aw:
	Z = -1
	goto ax
F:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	Fn1764(m, b+3088, b+208, b+192, b+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto o
V:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dB
	Fn1764(m, b+3088, b+32, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dD
	d = base.F64_add(d, float64(1))
	goto q
U:
	dP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto G
	}
	u = base.I32_trunc_sat_f64_u(r)
ay:
	if 2147483646 < uint32(u) {
		goto H
	}
	if base.F64_ne(r, base.F64_convert_i32_u(u)) != 0 {
		goto H
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn3771(m, base.I32_trunc_sat_f64_u(dP), u, b+48)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dl
az:
	du = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dv
	d = base.F64_add(d, float64(1))
	goto q
G:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aA
	}
	aa = 0
aB:
	u = aa
	goto ay
aA:
	aa = -1
	goto aB
H:
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	Fn1764(m, b+3088, b+96, b+80, b+64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dt
	goto az
}
