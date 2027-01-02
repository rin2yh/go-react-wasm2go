package p180

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p179"
	"unsafe"
)

func Fn188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, b, a4, a5, w, x, c, e, a6, f, y, a7, I, J, K, a8 int32
	var L, g, a9, h, z, ba, N, O, P, bb, bc, Q, i, bd, j, be int32
	var k, A, bf, R, S, T, bg, bh, bi, bj, U, l, bk, n, B, bl int32
	var V, W, X, bm, bn, bo, bp, Y, o, bq, p, C, br, Z, aa, ab int32
	var bs, bt, bu, q, r, ac, bv, ad, s, bw, t, D, bx, ae, af, ag int32
	var by, bz, ah, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, u, v, ai, bQ, bR, bS, bT, bU int32
	var d, bV, bW, bX, bY, aj, ak, bZ, b0, b1, b2, al, am, b3, b4, b5 int64
	var b6, E, b7, b8, b9, ca, cb, cc, cd, ce, an, ao, ap, aq, ar, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, as, at, au, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, av, aw, ax, cL, cM, ay, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var az, cV, cW, cX, F, aA, aB, aC, aD, cY, cZ, c0, c1, aE, aF, aG int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, aH, aI, db, dc, dd, de, df int64
	var aJ, aK, G, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, aL int64
	var aM, aN, ds, dt, du, dv, dw, dx, dy, dz, dA, aO, aP, dB, dC, dD int64
	var dE, dF, aQ, aR, H, dG, dH, dI, dJ, aS, dK, dL, dM, dN, dO, aT int64
	var aU, aV, aW, aX, aY, aZ, a0, dP, dQ, dR, dS, a1, a2, dT, dU, dV int64
	var dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea float64
	a3 = m.G0
	b = a3 - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+1392)) < 131073 {
		goto d
	}
	Fn8678(m, b+1392)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	w = 0
	x = Fn10106(m, w, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto k
	}
	e = w
l:
	if e == 0 {
		f = w
		goto m
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a6
m:
	if f == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(y)>>16) != f {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	I = c + a7
	J = y & 65535
	K = J << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bW
	dY = *(*float64)(unsafe.Add(a, uint32(I+K+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dY
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aj
	L = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 7 {
		goto o
	}
	g = L
p:
	if g == 0 {
		h = L
		goto q
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a9
q:
	if h == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(z)>>16) != h {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	N = c + ba
	O = z & 65535
	P = O << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b0
	d0 = *(*float64)(unsafe.Add(a, uint32(N+P+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d0
r:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = am
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	Fn186(m, b+1184, b, b+768, b+752)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b6
	Q = 0
	Fn10112(m, x, Q, b+736)
	a = m.M
	i = c + x
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(x)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if E != 5 {
		goto s
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b8
	Fn9238(m, l0, b+704)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
t:
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		goto c
	}
	if an != 7 {
		goto u
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(d3) == 0 {
		goto c
	}
u:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bh == 0 {
		goto v
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ap
	aq = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	Fn9303(m, b+1328, b+688, b+672, -378767545)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if E != 5 {
		goto w
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cg
	Fn9238(m, b+1312, b+640)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
x:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if cn&4294967167 != 67 {
		goto y
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cp
z:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4694438218471309312
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 4682408805349195776
	Fn10143(m, b+1280, 3, b+1120)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	Fn9870(m, b+1360, b+608, b+592, b+576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
c:
	ad = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cQ == 7 {
		goto A
	}
	s = ad
B:
	if s == 0 {
		t = ad
		goto C
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bw
C:
	if t == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[4])))
	if int32(uint32(D)>>16) != t {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ae = c + bx
	af = D & 65535
	ag = af << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cR
	d9 = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d9
D:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	az = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cX
	Fn9881(m, b+1264, b+448, b+432)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if F == 0 {
		goto b
	}
	if base.I32_wrap_i64(F) == 5 {
		goto b
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	ah = 0
	if base.B2i32(F != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ea) != ah) == ah {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bA == 0 {
		goto E
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	aC = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	Fn9303(m, b+1200, b+416, b+400, -378767545)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c1
	Fn10157(m, b+1200, b+384, 128016, 5470944)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	Fn10157(m, b+1200, b+368, 222232, 5471016)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aG
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c2
	if aG&4294967167 != 67 {
		goto F
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
G:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = da
	Fn10157(m, b+1200, b+336, 128016, 5471088)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	Fn10157(m, b+1248, b+320, 222240, 5471160)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if db&4294967167 != 67 {
		goto H
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dd
I:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aK
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4687606746569506816
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	Fn10143(m, b+1216, 5, b+960)
	a = m.M
	di = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	Fn9870(m, b+1200, b+288, b+272, b+256)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dp
b:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bR == 0 {
		goto J
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aU
	aV = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn9303(m, b+1200, b+96, b+80, -2121884290)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dQ
	Fn9870(m, b+1200, b+64, b+48, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
K:
	m.G0 = b + 3440
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(dX)
	goto l
e:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bY
	Fn9162(m, b+1200, b+800, 593440, 5470512)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(dZ)
	goto p
f:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	Fn9162(m, b+1200, b+784, 592328, 5470584)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto r
s:
	d1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto L
	}
	j = 0
M:
	if j == 0 {
		k = Q
		goto N
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = be
N:
	if k == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(A)>>16) != k {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + bf
	S = A & 65535
	T = S << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ca
	d2 = *(*float64)(unsafe.Add(a, uint32(R+T+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d2
O:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto t
L:
	j = base.I32_trunc_sat_f64_u(d1)
	goto M
h:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	Fn9162(m, b+1200, b+720, 592344, 5470656)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto O
v:
	if E != 5 {
		goto P
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cz
	Fn9238(m, b+1344, b+544)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
Q:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if cG&4294967167 != 67 {
		goto R
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cI
S:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4694438218471309312
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = 4682408805349195776
	Fn10143(m, b+1312, 3, b+1072)
	a = m.M
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	q = Fn10049(m, bu, 72)
	a = m.M
	r = c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cM
	Fn10109(m, q, ac, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(q)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cP
	Fn9301(m, b+1360, b+496, b+480)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
w:
	U = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto T
	}
	l = U
U:
	if l == 0 {
		n = U
		goto V
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bk
V:
	if n == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[7])))
	if int32(uint32(B)>>16) != n {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + bl
	W = B & 65535
	X = W << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ci
	d5 = *(*float64)(unsafe.Add(a, uint32(V+X+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d5
W:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cm
	goto x
T:
	l = base.I32_trunc_sat_f64_u(d4)
	goto U
i:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ck
	Fn9162(m, b+1200, b+656, 592344, 5470728)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto W
y:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cr
	Fn9072(m, b+1200, b+624)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto z
P:
	Y = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto X
	}
	o = Y
Y:
	if o == 0 {
		p = Y
		goto Z
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bq
Z:
	if p == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(C)>>16) != p {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + br
	aa = C & 65535
	ab = aa << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cB
	d7 = *(*float64)(unsafe.Add(a, uint32(Z+ab+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = d7
aa:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cF
	goto Q
X:
	o = base.I32_trunc_sat_f64_u(d6)
	goto Y
j:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cD
	Fn9162(m, b+1200, b+560, 592344, 5470800)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto aa
R:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cK
	Fn9072(m, b+1200, b+528)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto S
A:
	s = base.I32_trunc_sat_f64_u(d8)
	goto B
g:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	Fn9162(m, b+1200, b+464, 720480, 5470872)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto D
E:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dr
	Fn10157(m, b+1200, b+240, 128016, 5471232)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn10157(m, b+1200, b+224, 222232, 5471304)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aN
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ds
	if aN&4294967167 != 67 {
		goto ab
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = du
ac:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	Fn10157(m, b+1200, b+192, 128016, 5471376)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn10157(m, b+1296, b+176, 222240, 5471448)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dB&4294967167 != 67 {
		goto ad
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dD
ae:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aR
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4687606746569506816
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = H
	Fn10143(m, b+1248, 5, b+880)
	a = m.M
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	u = Fn10049(m, bP, 72)
	a = m.M
	v = c + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dJ
	Fn10109(m, u, ai, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(u)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	Fn9301(m, b+1200, b+128, b+112)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dO
	goto b
F:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c6
	Fn9072(m, b+1200, b+352)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto G
H:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = df
	Fn9072(m, b+1200, b+304)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto I
ab:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dw
	Fn9072(m, b+1200, b+208)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ac
ad:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dF
	Fn9072(m, b+1200, b+160)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ae
J:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9192(m, b+1200, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dW
	goto K
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aI, b, aJ, aK, d, e, aL, aM, aN, aO, F, f, aP, G, aQ, aR int32
	var aS, H, g, aT, I, aU, aV, aW, r, s, J, aX, aY, K, h, aZ int32
	var L, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, N, bc, bd int32
	var be, bf, O, w, bg, bh, n, bi, bj, P, x, bk, bl, o, bm, bn int32
	var Q, y, bo, bp, p, z, R, i, bq, br, S, bs, bt, T, j, U int32
	var bu, bv, bw int32
	var c, V, W, bx, by, bz, bA, X, Y, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, Z, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, aa, b2, b3, b4, b5, b6, ab, b7, b8, b9, ca int64
	var ac, ad, ae, af, cb, cc, cd, ce, cf, ag, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, t, cp, cq, ah, ai, u, cr, cs, ct, cu, aj, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, ak, cP, cQ, al, cR, cS, am, an, A, cT, cU, cV, cW, cX int64
	var B, ao, cY, cZ, c0, c1, c2, c3, c4, c5, q, c6, c7, c8, c9, C int64
	var da, ap, db, dc, dd, de, df, dg, dh, di, l, dj, dk, dl, dm, D int64
	var dn, aq, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ar, as int64
	var dA, dB, dC, dD, dE, at, au, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 float64
	var d6, d7, d8, d9, ea, eb, ec, av, aw, ax, E, ay, az, ed, k, aA float64
	var aB, aC, v, aD, aE, aF, aG, ee, aH, ef float64
	aI = m.G0
	b = aI - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aJ-(b+1360)) < 131073 {
		goto g
	}
	Fn8678(m, b+1360)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	dQ = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = V
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	dR = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = by
	Fn9876(m, b+1312, b+1008, b+992, b+976, b+960)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if aM != 72 {
		goto l
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aN = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dS))+12))
	if aN == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = X
	Fn10157(m, b+1264, b+848, 111680, 5861760)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bG
	dT = *(*float64)(unsafe.Add(a, uint32(l5)))
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	F = 4
	Fn9120(m, b+1200, F)
	a = m.M
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	f = d + base.I32_trunc_sat_f64_u(dU)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693531946012114944
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dV
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bI)
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dW
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = dT
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if G != 0 {
		goto n
	}
	aQ = Fn10115(m, 842848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aQ)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bM
	Fn9394(m, b+3408, b+832, 2539608, b+816)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bS
	Fn9870(m, b+3408, b+800, b+784, b+768)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
p:
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = d1
q:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = t
	cp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = t
	Fn9881(m, l0, b+672, b+656)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d6
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ah
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ai
	d7 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d7
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	Fn9876(m, b+3408, b+640, b+624, b+608, b+592)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aj
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cv
	if base.I32_wrap_i64(aj) != 72 {
		goto r
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(d8))+12))
	if a5 == 0 {
		goto s
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cx
	Fn10157(m, b+1280, b+528, 212544, 5861904)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cB
	Fn9881(m, b+3408, b+512, b+496)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
t:
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = d9
u:
	ea = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ea
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cO
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cP
	Fn10157(m, b+3408, b+464, 487464, 5861976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cQ
	eb = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eb
	al = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if base.B2i32(al == 0) == 0 {
		goto v
	}
	av = float64(0)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = av
x:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = A
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cT
	if 1 < uint64(A+-1) {
		goto y
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto h
	}
i:
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	k = ed
z:
	q = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = k
	if 1 < uint64(q+-1) {
		goto A
	}
	aA = float64(0)
	if base.F64_gt(k, aA)|base.F64_lt(k, aA) == 1 {
		goto j
	}
	l = q
	v = k
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	if 1 < uint64(l+-1) {
		goto B
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto k
	}
f:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dx
	z = Fn10106(m, 0, 2)
	a = m.M
	R = 3
	Fn9120(m, b+3408, R)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dz
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	i = d + base.I32_trunc_sat_f64_u(ee)
	bq = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bq)
	br = 1799
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ar
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if S != 0 {
		goto C
	}
	bs = Fn10115(m, 842968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bs)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dC
	Fn9394(m, b+3408, b+128, 2539752, b+112)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
D:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dE
	Fn10112(m, z, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+z))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 72
	aH = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aH
	T = 4
	Fn9120(m, b+1216, T)
	a = m.M
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	j = d + base.I32_trunc_sat_f64_u(ef)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 122161091
	at = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695488045917405184
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = at
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if U != 0 {
		goto E
	}
	bu = Fn10115(m, 843008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bu)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	Fn9394(m, b+3408, b+80, 2539824, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
F:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
	Fn9876(m, b+3408, b+48, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		m.G0 = b + 3424
		return
	}
a:
	return
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ac
	Fn10157(m, b+3408, b+944, 111680, 6313632)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cc
	d2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = 4
	Fn9120(m, b+1168, K)
	a = m.M
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	h = d + base.I32_trunc_sat_f64_u(d4)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = d3
	aZ = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693531946012114944
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ce)
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = d5
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cd)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = d2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if L != 0 {
		goto G
	}
	a0 = Fn10115(m, 909264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(a0)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ci
	Fn9394(m, b+3408, b+928, 5861832, b+912)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
H:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = co
	Fn9870(m, b+1296, b+896, b+880, b+864)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto q
m:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bY
	H = 4
	Fn9120(m, b+1232, H)
	a = m.M
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	g = d + base.I32_trunc_sat_f64_u(dX)
	aT = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693531946012114944
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bZ)
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(b0)
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = d0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(b1)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if I != 0 {
		goto I
	}
	aU = Fn10115(m, 842896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aU)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	Fn9394(m, b+3408, b+752, 2539680, b+736)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
J:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	r = Fn10049(m, aW, 72)
	a = m.M
	s = d + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	J = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b6
	Fn10109(m, r, J, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(r)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b9
	Fn9301(m, b+3408, b+704, b+688)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto p
n:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(G)
	goto o
I:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(I)
	goto J
G:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(L)
	goto H
r:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cG
	Fn10157(m, b+1248, b+576, 212544, 6313704)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cK
	Fn9881(m, b+3408, b+560, b+544)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cM
	goto u
s:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cD
	Fn8734(m, b+3408, b+480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	N = base.B2i32(al != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ec) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(N)
	if N != 1 {
		goto x
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	Fn10157(m, b+3408, b+448, 139696, 5862048)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	bd = Fn10129(m, b+432, 615224, 4)
	a = m.M
	av = base.F64_convert_i32_s(bd)
	goto w
h:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cX
	Fn10157(m, b+3408, b+400, 132312, 5862120)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	B = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = E
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	if B != 1 {
		goto K
	}
	n = base.B2i32(ao == 1) & base.F64_eq(E, ay)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	az = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = az
	k = az
	goto z
y:
	if A == 0 {
		goto i
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cV
	be = Fn10003(m, b+416)
	a = m.M
	if be == 0 {
		goto i
	}
	goto h
K:
	O = base.I32_wrap_i64(ao)
	w = base.I32_wrap_i64(B)
	if w&-129 != 67 {
		goto L
	}
	if O&-129 == 67 {
		cY = *(*int64)(unsafe.Add(a, uint32(b)+3416))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = cY
		cZ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = c0
		c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = c1
		bg = Fn10130(m, b+352, b+336)
		a = m.M
		n = bg
		goto b
	}
L:
	if w != O {
		n = 0
		goto b
	}
	if w == 4 {
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = c2
		c3 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
		c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = c5
		bh = Fn10146(m, b+384, b+368)
		a = m.M
		n = base.B2i32(bh == 0)
		goto b
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(ay))
	goto b
j:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c9
	Fn10157(m, b+3408, b+304, 842824, 5862192)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	da = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = da
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aB = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if C != 1 {
		goto M
	}
	o = base.B2i32(ap == 1) & base.F64_eq(aC, aB)
c:
	l = 2
	v = base.F64_convert_i32_s(o)
	goto e
A:
	if q == 0 {
		l = 0
		v = k
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	bi = Fn10003(m, b+320)
	a = m.M
	if bi == 0 {
		l = q
		v = k
		goto e
	}
	goto j
M:
	P = base.I32_wrap_i64(ap)
	x = base.I32_wrap_i64(C)
	if x&-129 != 67 {
		goto N
	}
	if P&-129 == 67 {
		db = *(*int64)(unsafe.Add(a, uint32(b)+1288))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = db
		dc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
		dd = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
		de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
		bk = Fn10130(m, b+256, b+240)
		a = m.M
		o = bk
		goto c
	}
N:
	if x != P {
		o = 0
		goto c
	}
	if x == 4 {
		df = *(*int64)(unsafe.Add(a, uint32(b)+1288))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = di
		bl = Fn10146(m, b+288, b+272)
		a = m.M
		o = base.B2i32(bl == 0)
		goto c
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(aC) == base.I32_trunc_sat_f64_u(aB))
	goto c
k:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	Fn10157(m, b+3408, b+208, 842448, 5862264)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = D
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aF = *(*float64)(unsafe.Add(a, uint32(l5)))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if D != 1 {
		goto O
	}
	p = base.B2i32(aq == 1) & base.F64_eq(aG, aF)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_s(p)
	goto f
B:
	if l == 0 {
		goto f
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dk
	bm = Fn10003(m, b+224)
	a = m.M
	if bm == 0 {
		goto f
	}
	goto k
O:
	Q = base.I32_wrap_i64(aq)
	y = base.I32_wrap_i64(D)
	if y&-129 != 67 {
		goto P
	}
	if Q&-129 == 67 {
		do = *(*int64)(unsafe.Add(a, uint32(b)+1272))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = do
		dp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
		bo = Fn10130(m, b+160, b+144)
		a = m.M
		p = bo
		goto d
	}
P:
	if y != Q {
		p = 0
		goto d
	}
	if y == 4 {
		ds = *(*int64)(unsafe.Add(a, uint32(b)+1272))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(l5)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = dv
		bp = Fn10146(m, b+192, b+176)
		a = m.M
		p = base.B2i32(bp == 0)
		goto d
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(aG) == base.I32_trunc_sat_f64_u(aF))
	goto d
C:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(S)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(U)
	goto F
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a4, a, a5, a6, p, a7, a8, a9, Q, ba, bb, bc, R, bd, be, bf int32
	var S, T, E, U, l, u, bg, v, n, w, V, bh, bi, bj, bk, bl int32
	var bm, bn, W, bo, X, bp, bq, br, Y, bs, Z, bt, bu, bv, aa, bw int32
	var ab, j, bx, by, ac, x, bz, ad, bA, bB, bC, y, bD, ae, bE, bF int32
	var bG, bH, bI, af, ag, F, z, bJ, bK, bL, bM, k, ah, bN, A, B int32
	var bO, ai, bP, bQ, aj, bR int32
	var c, ak, bS, bT, al, am, bU, bV, an, bW, bX, ao, ap, bY, bZ, G int64
	var b0, aq, ar, b1, b2, b3, b4, b5, b6, as, at, b7, b8, H, b9, au int64
	var av, ca, cb, cc, cd, ce, cf, I, cg, ch, ci, cj, ck, cl, aw, cm int64
	var J, K, cn, co, cp, cq, cr, cs, ax, ct, ay, d, cu, az, e, cv int64
	var aA, f, cw, aB, aC, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aD int64
	var cH, aE, aF, cI, cJ, aG, cK, L, aH, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, aI, cV, aJ, aK, cW, cX, aL, cY, N, aM, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, g, aN, db, dc, dd, de, aO int64
	var aP, df, aQ, aR, dg, dh, di, dj, aS, aT, dk, aU, aV, dl, dm, dn int64
	var do, dp, dq, dr, ds, C, aW, aX, dt, du, dv, dw, dx, dy, dz, dA int64
	var D, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, aY, q, dL, dM, aZ, r, dN, dO, s, h, dP, O, a0, dQ float64
	var dR, dS, dT, dU, dV, dW, dX, t, i, dY, a1, o, P, dZ, a2, a3 float64
	a4 = m.G0
	a = a4 - 3600
	m.G0 = a
	if 33030144 <= uint32(a+1520) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a5-(a+1520)) < 131073 {
		goto d
	}
	Fn8678(m, a+1520)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	p = Fn10114(m, 0, 2)
	b = m.M
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	bS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ak
	Fn9878(m, a+1440, a+1056, a+1040)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if base.I32_wrap_i64(al) != 4 {
		goto g
	}
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = am
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bV
	an = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = am
	Fn9070(m, a+1424, 3, a+1008, a+992)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	q = dJ
h:
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ao
	ap = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ap
	bY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ap
	Fn9878(m, a+3584, a+976, a+960)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = G
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b0
	if base.I32_wrap_i64(G) != 4 {
		goto i
	}
	aq = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aq
	ar = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ar
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ar
	Fn9070(m, a+3584, 3, a+928, a+912)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = b4
	dL = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	r = dL
j:
	as = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = as
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = at
	b7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = at
	Fn9878(m, a+3584, a+896, a+880)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = H
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b9
	if base.I32_wrap_i64(H) != 4 {
		goto k
	}
	au = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = au
	av = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = av
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = av
	Fn9070(m, a+3584, 3, a+848, a+832)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cd
	dN = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	s = dN
l:
	I = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = s
	T = 0
	E = *(*int32)(unsafe.Add(b, _consts[0]))
	U = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
	l = Fn10049(m, U, 72)
	b = m.M
	u = E + l
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 3
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = l + 16
	*(*int32)(unsafe.Add(b, uint32(u))) = T
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ch
	Fn10109(m, l, T, a+816)
	b = m.M
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cj
	Fn10109(m, l, 1, a+800)
	b = m.M
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cl
	Fn10109(m, l, 2, a+784)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 3
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(l)
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aw
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cm
	Fn8761(m, a+3584, a+768)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	v = E + p
	J = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(J)
	*(*float64)(unsafe.Add(b, uint32(v)+8)) = h
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto m
	}
	Fn10056(m, p)
	b = m.M
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = K
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = K
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = K
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = h
	n = Fn10049(m, U, 72)
	b = m.M
	w = E + n
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 3
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = n + 16
	V = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = V
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = co
	Fn10109(m, n, V, a+752)
	b = m.M
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cq
	Fn10109(m, n, 1, a+736)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cs
	Fn10109(m, n, 2, a+720)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 3
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(n)
	ax = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ax
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ct
	Fn8762(m, a+3584, a+704)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	bi = 1
	*(*uint8)(unsafe.Add(b, uint32(v)+32)) = uint8(bi)
	O = base.F64_sub(h, dP)
	*(*float64)(unsafe.Add(b, uint32(v)+24)) = O
	a0 = float64(0)
	if base.F64_ne(O, a0) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = 0
	o = a0
b:
	bI = 3
	af = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(af<<1)+uint32(_consts[17]))))
	F = af * 12
	z = *(*int32)(unsafe.Add(b, uint32(F)+uint32(_consts[18])))
	bJ = *(*int32)(unsafe.Add(b, uint32(F)+uint32(_consts[19])))
	if uint32(bJ) <= uint32(z) {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(F)+uint32(_consts[18]))) = z + ag
	bK = *(*int32)(unsafe.Add(b, _consts[20]))
	bL = 72
	*(*uint8)(unsafe.Add(b, uint32(bK+int32(uint32(z)>>4)))) = uint8(bL)
	k = z
p:
	ah = 0
	bN = *(*int32)(unsafe.Add(b, _consts[0]))
	A = bN + k
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = ah
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = bI
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = k + 16
	*(*int32)(unsafe.Add(b, uint32(A))) = ah
	P = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	C = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if C&-129 != 67 {
		goto q
	}
	B = -32
r:
	bO = *(*int32)(unsafe.Add(b, uint32(B)+uint32(_consts[21])))
	if bO != base.I32_trunc_sat_f64_u(P) {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(B)+uint32(_consts[22]))) = 0
s:
	ai = B + 4
	if ai != 0 {
		B = ai
		goto r
	}
q:
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = C
	if base.I32_wrap_i64(C) != 4 {
		goto t
	}
	aW = 4645040803167600640
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aW
	aX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aX
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aX
	Fn9070(m, a+3584, 2, a+96, a+80)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dw
u:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dA
	aj = 0
	Fn10112(m, k, aj, a+64)
	b = m.M
	a3 = float64(100)
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_mul(o, a3)
	D = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dB
	Fn10112(m, k, 1, a+48)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = base.F64_mul(h, a3)
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dC
	Fn10112(m, k, 2, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(k)
	bR = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bR == aj {
		goto v
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dG
	Fn10004(m, l0, a+16, a)
	b = m.M
w:
	m.G0 = a + 3600
	return
a:
	return
g:
	if al == 1 {
		Q = a + 1440
		goto x
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bX
	Fn9067(m, a+3584, a+1024)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = a + 3584
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	dK = *(*float64)(unsafe.Add(b, uint32(Q)))
	aY = base.F64_div(dK, float64(255))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = aY
	q = aY
	goto h
i:
	if G == 1 {
		R = a + 1440
		goto y
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b6
	Fn9067(m, a+3584, a+944)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	R = a + 3584
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	dM = *(*float64)(unsafe.Add(b, uint32(R)))
	aZ = base.F64_div(dM, float64(255))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = aZ
	r = aZ
	goto j
k:
	if H == 1 {
		S = a + 1440
		goto z
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cf
	Fn9067(m, a+3584, a+864)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	S = a + 3584
z:
	dO = *(*float64)(unsafe.Add(b, uint32(S)))
	s = base.F64_div(dO, float64(255))
	goto l
n:
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ay
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = q
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cu
	Fn813(m, a+1504, p, a+688, a+672, a+656)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = r
	az = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = az
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = az
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cv
	Fn813(m, a+1488, p, a+640, a+624, a+608)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = s
	aA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aA
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aA
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cw
	Fn813(m, a+1472, p, a+592, a+576, a+560)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if base.F64_ne(q, h) != 0 {
		goto A
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if base.I32_wrap_i64(aB) == 4 {
		goto B
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if aC&4294967295 != 4 {
		goto C
	}
B:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cA
	Fn9070(m, a+3584, 1, a+320, a+304)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cC
	j = a + 1440
c:
	c9 = *(*int64)(unsafe.Add(b, uint32(j)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(j)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = da
D:
	t = base.F64_div(O, h)
	i = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	g = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if g&-129 == 67 {
		goto E
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = g
	aN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aN
	if g == aN {
		goto F
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = de
	bx = Fn10149(m, a+288, a+272)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == -1 {
		goto e
	}
G:
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aS
	aT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aS
	dk = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dk
	bE = Fn10149(m, a+224, a+208)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 1 {
		o = t
		goto b
	}
	if base.I32_wrap_i64(g) != 4 {
		goto H
	}
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aU
	aV = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aV
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dm
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aV
	Fn9070(m, a+3584, 1, a+176, a+160)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = do
I:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ds
	o = t
	goto b
A:
	if base.F64_ne(r, h) != 0 {
		goto J
	}
	aD = 1
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if cH != aD {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	dS = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_add(dS, float64(0.3333333333333333))
	L = aD
L:
	if base.I32_wrap_i64(L) == 4 {
		goto M
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if aH&4294967295 != 4 {
		goto N
	}
M:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cO
	Fn9070(m, a+3584, 1, a+384, a+368)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cQ
	j = a + 1424
	goto c
C:
	if aB == 1 {
		W = a + 1472
		goto O
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cE
	Fn9067(m, a+3584, a+352)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	W = a + 3584
O:
	dQ = *(*float64)(unsafe.Add(b, uint32(W)))
	if aC == 1 {
		X = a + 1488
		goto P
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cG
	Fn9067(m, a+3568, a+336)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	X = a + 3568
P:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	dR = *(*float64)(unsafe.Add(b, uint32(X)))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_sub(dQ, dR)
	j = a + 1440
	goto c
J:
	if base.F64_ne(s, h) != 0 {
		goto D
	}
	aI = 1
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if cV != aI {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	dV = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_add(dV, float64(0.6666666666666666))
	N = aI
R:
	if base.I32_wrap_i64(N) == 4 {
		goto S
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if aM&4294967295 != 4 {
		goto T
	}
S:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c2
	Fn9070(m, a+3584, 1, a+480, a+464)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c4
	j = a + 1424
	goto c
K:
	aE = 4599676419421066581
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aE
	aF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aF
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cJ
	Fn9558(m, a+3584, a+448, a+432)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aG
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cK
	L = aG
	goto L
N:
	if L == 1 {
		Y = a + 1440
		goto U
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cS
	Fn9067(m, a+3584, a+416)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Y = a + 3584
U:
	dT = *(*float64)(unsafe.Add(b, uint32(Y)))
	if aH == 1 {
		Z = a + 1472
		goto V
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cU
	Fn9067(m, a+3568, a+400)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Z = a + 3568
V:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	dU = *(*float64)(unsafe.Add(b, uint32(Z)))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_sub(dT, dU)
	j = a + 1424
	goto c
Q:
	aJ = 4604180019048437077
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aK
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cX
	Fn9558(m, a+3584, a+544, a+528)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aL
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cY
	N = aL
	goto R
T:
	if N == 1 {
		aa = a + 1440
		goto W
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c6
	Fn9067(m, a+3584, a+512)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aa = a + 3584
W:
	dW = *(*float64)(unsafe.Add(b, uint32(aa)))
	if aM == 1 {
		ab = a + 1504
		goto X
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c8
	Fn9067(m, a+3568, a+496)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ab = a + 3568
X:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	dX = *(*float64)(unsafe.Add(b, uint32(ab)))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_sub(dW, dX)
	j = a + 1424
	goto c
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_add(a1, float64(-1))
	goto I
Y:
	y = -32
Z:
	bD = *(*int32)(unsafe.Add(b, uint32(y)+uint32(_consts[21])))
	if bD != ac {
		goto aa
	}
	*(*int32)(unsafe.Add(b, uint32(y)+uint32(_consts[22]))) = 0
aa:
	ae = y + 4
	if ae != 0 {
		y = ae
		goto Z
	}
	goto G
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_add(i, float64(1))
	o = t
	goto b
e:
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aR
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dh
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aR
	Fn9559(m, a+3584, a+144, a+128)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dj
	o = t
	goto b
E:
	ac = base.I32_trunc_sat_f64_u(i)
	x = -32
ac:
	bz = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[21])))
	if bz != ac {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[22]))) = 0
ad:
	ad = x + 4
	if ad != 0 {
		x = ad
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aO
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aO
	df = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = df
	bA = Fn10149(m, a+256, a+240)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != -1 {
		goto Y
	}
	goto e
F:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ab
	}
	if base.F64_gt(i, float64(1)) != 0 {
		a1 = i
		goto f
	}
	o = t
	goto b
H:
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dq
	Fn9067(m, a+3584, a+192)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	a1 = dY
	goto f
o:
	bM = Fn10019(m, ag, 72)
	b = m.M
	k = bM
	goto p
t:
	if C == 1 {
		a2 = P
		goto ae
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dy
	Fn9067(m, a+3584, a+112)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dZ = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	a2 = dZ
ae:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_mul(a2, float64(360))
	goto u
v:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dI
	goto w
}
func Fn1356(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, a7, a8, a9, K, ba, bb, bc, bd, be, L, bf, bg, bh, bi, bj int64
	var bk, bl, N, bm, bn, bo, bp, bq, br, A, O, bs, B, C, P, Q int64
	var R, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, S, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, T, bN, bO, bP, bQ, bR, bS, U, bT, bU int64
	var bV, bW, bX, p, V, W, X, bY, bZ, b0, b1, b2, q, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, Y, cb, cc, Z, aa, ab, cd, ce, cf, cg, ch int64
	var ac, ad, ci, cj, ck, cl, cm, cn, co, cp, r, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, ae, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, af, ag, ah, ai, cM, D, aj, ak, cN, cO, cP, al, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, am, cY, cZ, c0, an, ao int64
	var c1, b, ap, c2, aq, E, d, g, ar, as, F, c3, at, au, av, s int32
	var c4, aw, c5, c6, c7, t, c8, c9, da, u, v, ax, db, w, dc, dd int32
	var de, ay, x, df, az, dg, dh, aA, aB, di, dj, dk, aC, aD, aE, G int32
	var aF, h, dl, aG, dm, dn, do, dp, dq, dr, ds, dt, du, dv, k, dw int32
	var aH, dx, aI, aJ, dy, dz, dA, dB, dC, dD, dE, aK, dF, dG, aL, dH int32
	var f, aM, dI, aN, aO, dJ, aP, dK, dL, aQ, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, l, y, dX, e, aR, dY, dZ, d0, d1, d2, d3 int32
	var d4, H, i, aS, d5, d6, d7, z, d8, I, j, aT, d9, ea, n int32
	var J, aU, eb, ec, ed, ee, ef, eg, aV, aW, eh, aX, aY, ei, aZ, ej float64
	var a0, a1, ek, a2, el, a3, a4, em, en, a5, a6, o, eo, ep, eq, er float64
	_ = c9
	c = 0
	c1 = m.G0
	b = c1 - 1360
	m.G0 = b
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
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ap != 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aq = 1
	E = Fn10114(m, c2, aq)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = E + d
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(ar)
	as = d + ar
	F = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	J = *(*float64)(unsafe.Add(a, uint32(as)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = base.I64_extend_i32_u(F) & 255
	if uint32(aq) < uint32((F+-1)&255) {
		goto t
	}
	aU = float64(0)
	if base.F64_gt(J, aU)|base.F64_lt(J, aU) == 1 {
		goto g
	}
h:
	ay = 2
	Fn9120(m, b+1280, ay)
	a = m.M
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	x = d + base.I32_trunc_sat_f64_u(ee)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4607182418800017408
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(df)
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if az != 0 {
		goto u
	}
	dg = Fn10115(m, 743136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(dg)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bo
	Fn9394(m, b+1344, b+792, 2490936, b+776)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
v:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bq
w:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = br
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = A
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto x
	}
	Fn10056(m, E)
	a = m.M
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(aA)
	aB = d + aA
	O = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+32)))
	eg = *(*float64)(unsafe.Add(a, uint32(aB)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = O
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bs
	Fn10157(m, b+1344, b+760, 721928, 5520984)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	Fn10157(m, b+1344, b+744, 455464, 5521056)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = P
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = d + dk
	aV = *(*float64)(unsafe.Add(a, uint32(aC)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = aV
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = base.I64_extend_i32_u(aD) & 255
	aE = 0
	G = 2
	aF = Fn10106(m, aE, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aF))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 72
	aW = base.F64_convert_i32_u(aF)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = aW
	Fn9120(m, b+1168, G)
	a = m.M
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	h = d + base.I32_trunc_sat_f64_u(eh)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aD)
	dl = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dl)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aW
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aV
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(G)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if aG != 0 {
		goto y
	}
	dm = Fn10115(m, 743160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(dm)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bv
	Fn9394(m, b+1344, b+728, 2491008, b+712)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
z:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	Fn9876(m, b+1232, b+696, b+680, b+664, b+648)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if dp != 33 {
		goto A
	}
	dq = *(*int32)(unsafe.Add(a, _consts[26]))
	if dq != 0 {
		aX = float64(87832)
		goto B
	}
	dr = Fn9365(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aX = base.F64_convert_i32_u(dr)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aX
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = S
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	Fn9164(m, b+1344, b+616, b+600)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
C:
	aY = base.F64_convert_i32_u(E)
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_eq(ei, float64(0)) != 0 {
		aZ = aY
		goto i
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bK
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = 37
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = aY
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if k == 0 {
		goto c
	}
	dw = 0
	aH = *(*int32)(unsafe.Add(a, _consts[27]))
	if aH == dw {
		goto c
	}
	if uint32(k) < uint32(aH) {
		goto D
	}
	dx = *(*int32)(unsafe.Add(a, _consts[28]))
	aI = int32(uint32(k) >> 5)
	aJ = dx + aI&134217472 + aI&224
	bL = *(*int64)(unsafe.Add(a, uint32(aJ)))
	bM = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	if bL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(bM^-1) == 0 {
		goto c
	}
D:
	dy = *(*int32)(unsafe.Add(a, _consts[29]))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(k)>>9)))) = uint8(dz)
c:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
E:
	m.G0 = b + 1360
	return
i:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bO
	Fn10157(m, b+1312, b+584, 710344, 5521128)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if dB != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 1
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+base.I32_trunc_sat_f64_u(ej))))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(dD)
G:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(U+-1) {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		z = aK
		goto d
	}
	f = aK
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	aM = base.I32_trunc_sat_f64_u(aZ)
	dI = *(*int32)(unsafe.Add(a, uint32(f+aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f+dI)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aN)
	aO = f + aN
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	ek = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	Fn10157(m, b+1344, b+536, 710344, 5521200)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = a2
	if p == 0 {
		goto j
	}
	aP = base.I32_trunc_sat_f64_u(a2)
	if p != 7 {
		goto J
	}
	if aP == 0 {
		goto j
	}
J:
	dK = *(*int32)(unsafe.Add(a, _consts[30]))
	dL = Fn10113(m, dK+5995, aM)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(dL)
	aQ = base.I32_wrap_i64(p)
	if aQ == 81 {
		goto K
	}
	if aQ != 72 {
		goto L
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+aP)+12))
	if dM == 0 {
		goto M
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = V
	Fn10157(m, b+1344, b+376, 97256, 5521272)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = el
	X = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	Fn9870(m, b+1152, b+360, b+344, b+328)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
N:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b8
k:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cx
	l = b + 960
	y = b + 200
	dX = m.G0
	e = dX - 48
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if aR == 6 {
		goto O
	}
	if aR != 33 {
		goto P
	}
	cy = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cz
	Fn8721(m, e+32, e+16)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cB
	Fn8779(m, l, e)
	a = m.M
l:
	m.G0 = e + 48
	ae = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(ae+-1) {
		goto Q
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ed = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	w = l1 + 64
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dc != 0 {
		goto S
	}
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dd
	bi = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bj
	aZ = ed
	goto i
o:
	da = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	u = Fn10049(m, da, 72)
	a = m.M
	v = d + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = be
	Fn10109(m, u, ax, b+840)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(u)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bh
	Fn9309(m, b+1296, b+824, b+808)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto w
T:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aw)
	goto o
s:
	if ap == 1 {
		goto R
	}
	c7 = m.G0
	t = c7 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(t))) = 33554836
	c8 = *(*int32)(unsafe.Add(a, _consts[31]))
	c9 = Fn9991(m, c8, 33554854, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(at)
	au = d + at
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	eb = *(*float64)(unsafe.Add(a, uint32(au)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a9
	av = 2
	Fn9120(m, b+1248, av)
	a = m.M
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	s = d + base.I32_trunc_sat_f64_u(ec)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4607182418800017408
	c4 = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(c4)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if aw != 0 {
		goto T
	}
	c5 = Fn10115(m, 743112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(c5)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	Fn9394(m, b+1344, b+872, 2490864, b+856)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto o
t:
	if F&255 == 0 {
		goto h
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	c3 = Fn10003(m, b+888)
	a = m.M
	if c3 == 0 {
		goto h
	}
	goto g
a:
	return
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bk = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bl
	Fn10015(m, b+904)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(az)
	goto v
y:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aG)
	goto z
A:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	du = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn9034(m, b+1344, b+632, 32, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto C
F:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bQ
	Fn9872(m, b+1344, b+568)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bS
	goto G
b:
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = an
	goto E
d:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	Fn10157(m, b+1264, b+40, 3152, 5521488)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cW
	I = 2
	Fn9120(m, b+1216, I)
	a = m.M
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	j = z + base.I32_trunc_sat_f64_u(eq)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	er = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = er
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(cX)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(I)
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	if aT != 0 {
		goto U
	}
	d9 = Fn10115(m, 743224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+920)) = base.F64_convert_i32_u(d9)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	Fn9394(m, b+1344, b+24, 2491152, b+8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	n = b + 1216
	goto b
H:
	if U == 0 {
		dF = *(*int32)(unsafe.Add(a, _consts[0]))
		z = dF
		goto d
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bU
	dG = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = Fn10003(m, b+552)
	a = m.M
	if dH == dG {
		z = aL
		goto d
	}
	f = aL
	goto I
p:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cv
	goto k
e:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	Fn9106(m, b+1152, b+424, b+408, b+392)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto p
j:
	Fn10017(m, 42, 97192)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	Fn10157(m, b+1104, b+264, 97256, 6293976)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cn
	Fn9870(m, b+1344, b+248, b+232, b+216)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cp
	goto k
K:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	Fn8778(m, b+992, b+520)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(Y+-1) {
		goto V
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto q
	}
	goto e
M:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = q
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	Fn8733(m, b+1152, b+312, b+296, b+280)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto N
q:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	Fn10157(m, b+1344, b+488, 97256, 5521344)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = em
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ab
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ch
	Fn9870(m, b+1152, b+472, b+456, b+440)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto p
V:
	if Y == 0 {
		goto e
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cc
	dQ = Fn10003(m, b+504)
	a = m.M
	if dQ == 0 {
		goto e
	}
	goto q
O:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	en = *(*float64)(unsafe.Add(a, uint32(y)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+base.I32_trunc_sat_f64_u(en))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(d0)>>4) & 1)
	goto l
P:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto l
m:
	Fn9120(m, b+1344, 4)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	Fn10157(m, b+1136, b+168, 376, 5521416)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	Fn9306(m, b+1344, b+152, b+136)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	ag = af + -1
	if 3 < uint64(ag) {
		goto f
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto W
	}
	ah = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ah) {
		goto X
	}
	ai = ah
Y:
	D = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	Fn9895(m, b+1344, b+120, b+104, b+88, 1, b+952)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	H = 2
	Fn9120(m, b+1120, H)
	a = m.M
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	i = f + base.I32_trunc_sat_f64_u(ep)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cP)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = eo
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(H)
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if aS != 0 {
		goto Z
	}
	d5 = Fn10115(m, 743192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = base.F64_convert_i32_u(d5)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	Fn9394(m, b+1344, b+72, 2491080, b+56)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	n = b + 1120
	goto b
Q:
	if ae == 0 {
		goto n
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	d1 = Fn10003(m, b+184)
	a = m.M
	if d1 == 0 {
		goto n
	}
	goto m
f:
	D = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto r
W:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto f
	}
aa:
	cM = Fn9997(m, o)
	a = m.M
	D = cM
	goto r
X:
	ai = 9221120237041090560
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aS)
	n = b + 1120
	goto b
U:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aT)
	n = b + 1216
	goto b
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, Q, c, e int32
	var bk, f, v, bl, R, S, T, bm, bn, U, g, bo, h, w, bp, V int32
	var W, X, bq, br, bs, bt, Y, i, bu, j, x, bv, Z, aa, ab, bw int32
	var bx, by, bz, bA, bB, bC, bD, ac, k, bE, l, y, bF, ad, ae, af int32
	var bG, bH, ag, n, bI, o, z, bJ, ah, ai, aj, bK, ak, p, bL, q int32
	var A, bM, al, am, an, bN, bO, bP, bQ, bR, bS, bT, B, C, bU, bV int32
	var bW, bX, ao, r, bY, s, D, bZ, ap, aq, ar, b0, b1, as, t, b2 int32
	var u, E, b3, at, au, av, b4, b5, b6 int32
	var d, b7, b8, b9, ca, F, cb, cc, cd, aw, ax, ce, cf, cg, ch, G int64
	var ci, cj, ck, ay, az, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, H int64
	var I, aA, aB, cv, cw, cx, cy, cz, cA, cB, cC, aC, aD, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, aE, aF, cP, cQ, aG, aH, cR int64
	var cS, aI, cT, cU, aJ, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, J, K, aK, aL, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var aM, aN, di, dj, dk, dl, aO, dm, dn, do, aP, dp, dq, aQ, aR, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, aS int64
	var dH, dI, dJ, dK, dL, dM, dN, aT, aU, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, L, N, aV, aW, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, O, P, aX, aY, ee, ef, eg, eh int64
	var aZ, a0, a1, a2, ei, ej, ek, el, em, en, a3, a4, a5, eo, ep, eq float64
	var er, es, et, a6, a7, eu, ev, ew, ex float64
	a8 = m.G0
	b = a8 - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a9-(b+1264)) < 131073 {
		goto e
	}
	Fn8678(m, b+1264)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
e:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb != 0 {
		goto s
	}
	Fn9120(m, b+1248, 2)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l3))) = b8
s:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ca
	Fn10157(m, b+1088, b+928, 123784, 3539256)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = F
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cb
	if 1 < uint64(F+-1) {
		goto t
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto f
	}
b:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	Fn10157(m, b+1088, b+864, 135424, 3539400)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ci
	if 1 < uint64(G+-1) {
		goto u
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto g
	}
c:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cq
	Q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = *(*float64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cr == 7 {
		goto v
	}
	e = Q
w:
	if e == 0 {
		f = Q
		goto x
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bk
x:
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[37])))
	if int32(uint32(v)>>16) != f {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	R = c + bl
	S = v & 65535
	T = S << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cs
	ej = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ej
y:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = H
	aA = 4638637247447433216
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = I
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aA
	Fn9870(m, b+1088, b+784, b+768, b+752)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cy
	U = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cz == 7 {
		goto z
	}
	g = U
A:
	if g == 0 {
		h = U
		goto B
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bo
B:
	if h == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[38])))
	if int32(uint32(w)>>16) != h {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	V = c + bp
	W = w & 65535
	X = W << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cA
	el = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = el
C:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cE
	Fn9881(m, b+1216, b+720, b+704)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bs == 0 {
		goto D
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cI
	Fn9166(m, b+1200, b+688, 111736, b+672, 3539688, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cK
	Y = 0
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cL == 7 {
		goto E
	}
	i = Y
F:
	if i == 0 {
		j = Y
		goto G
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bu
G:
	if j == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != j {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Z = c + bv
	aa = x & 65535
	ab = aa << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cM
	en = *(*float64)(unsafe.Add(a, uint32(Z+ab+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = en
H:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aE
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cQ
	Fn10157(m, b+1088, b+640, 111736, 3539832)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aG
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cS
	Fn10157(m, b+1168, b+624, 123784, 3539904)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(aI+-1) {
		goto I
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto d
	}
J:
	a5 = float64(8971)
K:
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = a5
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cX
	Fn9876(m, b+1088, b+592, b+576, b+560, b+544)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c3
	ac = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c4 == 7 {
		goto L
	}
	k = ac
M:
	if k == 0 {
		l = ac
		goto N
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bE
N:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(y)>>16) != l {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ad = c + bF
	ae = y & 65535
	af = ae << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c5
	ep = *(*float64)(unsafe.Add(a, uint32(ad+af+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ep
O:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	aK = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aK
	Fn9870(m, b+1088, b+512, b+496, b+480)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dd
	ag = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l1)))
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if de == 7 {
		goto P
	}
	n = ag
Q:
	if n == 0 {
		o = ag
		goto R
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bI
R:
	if o == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[41])))
	if int32(uint32(z)>>16) != o {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ah = c + bJ
	ai = z & 65535
	aj = ai << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = df
	er = *(*float64)(unsafe.Add(a, uint32(ah+aj+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = er
S:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aM
	ak = 0
	es = *(*float64)(unsafe.Add(a, uint32(l1)))
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if di == 7 {
		goto T
	}
	p = ak
U:
	if p == 0 {
		q = ak
		goto V
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bL
V:
	if q == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[42])))
	if int32(uint32(A)>>16) != q {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + bM
	am = A & 65535
	an = am << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dj
	et = *(*float64)(unsafe.Add(a, uint32(al+an+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = et
W:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aO
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dm
	if base.I32_wrap_i64(aO) != 6 {
		goto X
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = do
	Fn8778(m, b+1008, b+368)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aP+-1) {
		goto Y
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto n
	}
o:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	B = Fn10049(m, bT, 72)
	a = m.M
	C = c + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(B)
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	Fn9302(m, b+1152, b+272, b+256, b+240)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
Z:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dN
aa:
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = 4688988557807714304
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aU
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dQ
	Fn9876(m, b+1088, b+224, b+208, b+192, b+176)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bW == 0 {
		goto ab
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dZ
	Fn9166(m, b+1136, b+160, 162888, b+144, 3540264, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d1
	ao = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d2 == 7 {
		goto ac
	}
	r = ao
ad:
	if r == 0 {
		s = ao
		goto ae
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bY
ae:
	if s == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[43])))
	if int32(uint32(D)>>16) != s {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ap = c + bZ
	aq = D & 65535
	ar = aq << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d3
	ev = *(*float64)(unsafe.Add(a, uint32(ap+ar+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ev
af:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = L
	aV = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	Fn9870(m, b+1088, b+112, b+96, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d9
	as = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l1)))
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ea == 7 {
		goto ag
	}
	t = as
ah:
	if t == 0 {
		u = as
		goto ai
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b2
ai:
	if u == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[44])))
	if int32(uint32(E)>>16) != u {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	at = c + b3
	au = E & 65535
	av = au << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eb
	ex = *(*float64)(unsafe.Add(a, uint32(at+av+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ex
r:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = P
	aX = 4681613858442313728
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eh
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		m.G0 = b + 3312
		return
	}
a:
	return
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == 0 {
		goto ak
	}
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ax
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	Fn9166(m, b+1232, b+896, 123784, b+880, 3539328, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
t:
	if F == 0 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cd
	bd = Fn10003(m, b+912)
	a = m.M
	if bd == 0 {
		goto b
	}
	goto f
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto aj
	}
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ay
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = az
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	Fn9166(m, b+1088, b+832, 135424, b+816, 3539472, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = co
	goto c
u:
	if G == 0 {
		goto c
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ck
	bh = Fn10003(m, b+848)
	a = m.M
	if bh == 0 {
		goto c
	}
	goto g
v:
	e = base.I32_trunc_sat_f64_u(ei)
	goto w
h:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cu
	Fn9162(m, b+1088, b+800, 267928, 3539544)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto y
z:
	g = base.I32_trunc_sat_f64_u(ek)
	goto A
i:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	Fn9162(m, b+1088, b+736, 269720, 3539616)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto C
E:
	i = base.I32_trunc_sat_f64_u(em)
	goto F
j:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cO
	Fn9162(m, b+1088, b+656, 270080, 3539760)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto H
d:
	a5 = float64(8459)
	goto K
I:
	if aI == 0 {
		goto d
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	bz = Fn10003(m, b+608)
	a = m.M
	if bz != 0 {
		goto J
	}
	goto d
L:
	k = base.I32_trunc_sat_f64_u(eo)
	goto M
k:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c7
	Fn9162(m, b+1088, b+528, 268080, 3539976)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto O
P:
	n = base.I32_trunc_sat_f64_u(eq)
	goto Q
l:
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dh
	Fn9162(m, b+1088, b+464, 305432, 3540048)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto S
T:
	p = base.I32_trunc_sat_f64_u(es)
	goto U
m:
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dl
	Fn9162(m, b+1088, b+448, 307912, 3540120)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto W
X:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dy
	Fn10157(m, b+1104, b+432, 207472, 6208296)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dE
	Fn9870(m, b+1088, b+416, b+400, b+384)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dG
	goto aa
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	Fn10157(m, b+1120, b+336, 207472, 3540192)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dw
	Fn9870(m, b+1152, b+320, b+304, b+288)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto Z
Y:
	if aP == 0 {
		goto o
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dq
	bO = Fn10003(m, b+352)
	a = m.M
	if bO == 0 {
		goto o
	}
	goto n
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	r = base.I32_trunc_sat_f64_u(eu)
	goto ad
p:
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d5
	Fn9162(m, b+1088, b+128, 268080, 3540336)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto af
ag:
	t = base.I32_trunc_sat_f64_u(ew)
	goto ah
q:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ed
	Fn9162(m, b+1088, b+64, 245008, 3540408)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn4110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, f, c, e, t, g, u, v, w, h, x, y, z int32
	var A, d, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var i, j, k, bv, bw, bx, by, bz, bA, bB, bC, bD, l, bE, n, o int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, p int64
	var el, em, en float64
	q = m.G0
	b = q - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(r-(b+1072)) < 131073 {
		goto b
	}
	Fn8678(m, b+1072)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	e = f + c
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = el
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f + t
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))))
	em = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bv
	Fn10157(m, b+1040, b+1008, 127168, 5814600)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bD
	Fn9876(m, b+1024, b+992, b+976, b+960, b+944)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = f + w
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2960)))
	en = *(*float64)(unsafe.Add(a, uint32(h)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bE
	Fn10157(m, b+1024, b+928, 127168, 5814672)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bK
	Fn9876(m, b+1024, b+912, b+896, b+880, b+864)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	B = Fn10113(m, d+6934, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(B)
	if z == A {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bO
	Fn9166(m, b+1024, b+848, 722464, b+832, 5814816, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bQ
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = Fn10113(m, d+6935, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(E)
	if D == 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	Fn9166(m, b+1024, b+816, 523960, b+800, 5814960, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bW
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = Fn10113(m, d+6936, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(H)
	if G == 0 {
		goto f
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	Fn9166(m, b+1024, b+784, 724400, b+768, 5815104, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b2
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = Fn10113(m, d+6937, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(K)
	if J == 0 {
		goto g
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	Fn9166(m, b+1024, b+752, 722528, b+736, 5815248, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b8
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	O = Fn10113(m, d+6938, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(O)
	if N == 0 {
		goto h
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cc
	Fn9166(m, b+1024, b+720, 723312, b+704, 5815392, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = Fn10113(m, d+6939, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(R)
	if Q == 0 {
		goto i
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ci
	Fn9166(m, b+1024, b+688, 727192, b+672, 5815536, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ck
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = Fn10113(m, d+6940, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(U)
	if T == 0 {
		goto j
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	Fn9166(m, b+1024, b+656, 729664, b+640, 5815680, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cq
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = Fn10113(m, d+6941, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(X)
	if W == 0 {
		goto k
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	Fn9166(m, b+1024, b+624, 729680, b+608, 5815824, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cw
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = Fn10113(m, d+6942, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aa)
	if Z == 0 {
		goto l
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cA
	Fn9166(m, b+1024, b+592, 729696, b+576, 5815968, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = Fn10113(m, d+6943, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ad)
	if ac == 0 {
		goto m
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	Fn9166(m, b+1024, b+560, 725336, b+544, 5816112, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cI
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = Fn10113(m, d+6944, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ag)
	if af == 0 {
		goto n
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	Fn9166(m, b+1024, b+528, 723312, b+512, 5816256, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cO
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = Fn10113(m, d+6945, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aj)
	if ai == 0 {
		goto o
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cS
	Fn9166(m, b+1024, b+496, 722176, b+480, 5816400, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cU
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = Fn10113(m, d+6946, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(am)
	if al == 0 {
		goto p
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	Fn9166(m, b+1024, b+464, 722232, b+448, 5816544, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c0
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = Fn10113(m, d+6947, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ap)
	if ao == 0 {
		goto q
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	Fn9166(m, b+1024, b+432, 727064, b+416, 5816688, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c6
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = Fn10113(m, d+6948, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(as)
	if ar == 0 {
		goto r
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	Fn9166(m, b+1024, b+400, 521376, b+384, 5816832, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dc
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	av = Fn10113(m, d+6949, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(av)
	if au == 0 {
		goto s
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
	Fn9166(m, b+1024, b+368, 57112, b+352, 5816976, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = di
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = Fn10113(m, d+6950, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(ay)
	if ax == 0 {
		goto t
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dm
	Fn9166(m, b+1024, b+336, 727464, b+320, 5817120, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = do
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = Fn10113(m, d+6951, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aB)
	if aA == 0 {
		goto u
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ds
	Fn9166(m, b+1024, b+304, 724456, b+288, 5817264, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = du
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aE = Fn10113(m, d+6952, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aE)
	if aD == 0 {
		goto v
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dy
	Fn9166(m, b+1024, b+272, 724040, b+256, 5817408, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dA
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = Fn10113(m, d+6953, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aH)
	if aG == 0 {
		goto w
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dE
	Fn9166(m, b+1024, b+240, 724096, b+224, 5817552, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dG
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aK = Fn10113(m, d+6954, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aK)
	if aJ == 0 {
		goto x
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dK
	Fn9166(m, b+1024, b+208, 721936, b+192, 5817696, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dM
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aN = Fn10113(m, d+6955, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aN)
	if aM == 0 {
		goto y
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dQ
	Fn9166(m, b+1024, b+176, 722000, b+160, 5817840, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dS
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aQ = Fn10113(m, d+6956, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aQ)
	if aP == 0 {
		goto z
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dW
	Fn9166(m, b+1024, b+144, 722408, b+128, 5817984, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dY
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aT = Fn10113(m, d+6957, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aT)
	if aS == 0 {
		goto A
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	Fn9166(m, b+1024, b+112, 732192, b+96, 5818128, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d4
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aW = Fn10113(m, d+6958, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aW)
	if aV == 0 {
		goto B
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d8
	Fn9166(m, b+1024, b+80, 722336, b+64, 5818272, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aZ = Fn10113(m, d+6959, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aZ)
	if aY == 0 {
		goto C
	}
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ee
	Fn9166(m, b+1024, b+48, 732344, b+32, 5818416, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eg
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a2 = Fn10113(m, d+6960, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(a2)
	if a1 == 0 {
		goto D
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ek
	Fn9166(m, b+1024, b+16, 732288, b, 5818560, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 3120
		return
	}
a:
	return
D:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
m:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, k, l, aT, aU, q, r, aV, aW, B int32
	var s, d, C, aX, aY, D, aZ, a0, a1, a2, E, a3, a4, a5, F, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, j, G, be, H, t, bf, e, I, bg int32
	var bh, J, bi, bj, u, bk, bl, bm, K, bn, L, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, n, o, N, bD, bE, bF int32
	var bG, bH, bI, bJ int32
	var c, O, P, Q, bK, bL, R, bM, bN, S, bO, T, U, bP, bQ, bR int64
	var bS, f, bT, bU, bV, bW, g, V, W, bX, bY, bZ, b0, b1, b2, X int64
	var v, b3, Y, b4, b5, Z, aa, b6, b7, ab, b8, b9, ca, cb, cc, ac int64
	var ad, ae, cd, ce, cf, cg, ch, w, ci, cj, ck, cl, cm, af, ag, ah int64
	var cn, co, ai, aj, h, cp, x, ak, cq, cr, y, cs, ct, cu, cv, i int64
	var al, am, cw, cx, cy, cz, an, cA, cB, p, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, ao, cN, cO, cP, cQ, cR, z, cS, cT, cU, ap int64
	var cV, cW, aq, cX, cY, cZ, c0, ar, as, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, at, au, c9, da, db, dc, dd, de, df, dg, av, aw, ax, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var ay, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var az int64
	var aA, aB, dO, dP, dQ, aC, aD, dR, dS, aE, aF, aG, dT, aH, dU, A float64
	var dV, aI, aJ, dW, aK, dX, dY, dZ, aL, aM, d0, d1 float64
	aN = m.G0
	b = aN - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aO-(b+1504)) < 131073 {
		goto p
	}
	Fn8678(m, b+1504)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
p:
	c = 0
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
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = O
	P = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = P
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	Fn9121(m, b+1488, b+976, b+960, b+944)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bL
	Fn10157(m, b+1472, b+928, 641384, 5455896)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(R+-1) {
		goto z
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto q
	}
b:
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ch
	Fn10157(m, b+3552, b+688, 684152, 5456832)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = w
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ci
	if 1 < uint64(w+-1) {
		goto A
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto r
	}
c:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	Fn8760(m, b+992, b+112)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = 0
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ay
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dz != ay {
		goto B
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_gt(d1, float64(0)) != 0 {
		goto e
	}
s:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 3568
	return
a:
	return
q:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	dO = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dO
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bO
	Fn10157(m, b+1440, b+896, 712624, 5455968)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = T
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1448)))
	if U == 72 {
		q = 0
		goto C
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bQ
	Fn9115(m, b+1424, b+880)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bS
	Fn10116(m, b+864)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	q = base.I32_trunc_sat_f64_u(dQ)
C:
	r = k + q
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[30]))
	B = base.I32_trunc_sat_f64_u(dP)
	s = k + B
	d = aV
D:
	if U != 72 {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if C <= d {
		goto f
	}
	if uint32(C) <= uint32(d) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aX) <= uint32(d) {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+aY+d<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = f
h:
	v = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b3
	if base.I32_wrap_i64(v) != 0 {
		Z = v
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(B)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b4
	Fn9424(m, b+1408, b+800, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	Z = b5
G:
	aa = Z
	F = d + 1
H:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b6
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dR
	a6 = Fn10113(m, aW+8596, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(a6)
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cc
	Fn4506(m, b+1392, b+784, b+768, b+752)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(l1)
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[49]))))
	dS = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dS
	ad = 4693776175032434688
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ac
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	Fn9901(m, b+3552, b+736, b+720, b+704)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = F
	goto D
z:
	if R == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bN
	aS = Fn10003(m, b+912)
	a = m.M
	if aS == 0 {
		goto b
	}
	goto q
g:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = X
	goto h
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if b0 != 0 {
		goto I
	}
	if q == 0 {
		goto b
	}
I:
	Fn10117(m)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	Fn9116(m, b+3552, b+816)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
E:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bU
	Fn9207(m, b+3552, b+848)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bW
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(a0) < 3 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(a1) <= 2 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(k+a2)+16))
	if g == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(g) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g
j:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(W+-1) {
		goto K
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto k
	}
	goto f
F:
	if f&4398046511104 != 0 {
		D = b + 3552
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
i:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = V
	goto j
J:
	if g&4398046511104 != 0 {
		E = b + 1136
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto j
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	aa = bZ
	F = d
	goto H
K:
	if W == 0 {
		goto k
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bY
	a3 = Fn10003(m, b+832)
	a = m.M
	if a3 != 0 {
		goto f
	}
	goto k
r:
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	Fn10157(m, b+3552, b+656, 684152, 5456904)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ag
	aG = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = aG
	ah = ag & 4294967295
	if ah == 72 {
		goto L
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = co
	Fn9115(m, b+3552, b+640)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	Fn10116(m, b+624)
	a = m.M
L:
	bd = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	G = j + l1
	be = *(*int32)(unsafe.Add(a, _consts[30]))
	H = base.I32_trunc_sat_f64_u(aG)
	t = j + H
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	e = bd
M:
	if ah != 72 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I <= e {
		goto l
	}
	if uint32(I) <= uint32(e) {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(bg) <= uint32(e) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bh+e<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto O
	}
	y = 1
	A = base.F64_reinterpret_i64(h)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = A
	L = e + 1
P:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if an == 0 {
		goto u
	}
	if an != 7 {
		goto Q
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.I32_trunc_sat_f64_u(dW) == 0 {
		goto u
	}
Q:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	Fn10157(m, b+3552, b+544, 96600, 5456976)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = p
	aK = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aK
	if p == 0 {
		goto v
	}
	if p != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto v
	}
R:
	if base.I32_wrap_i64(p) != 9 {
		goto S
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	Fn8799(m, b+3552, b+512)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
T:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cI
	Fn10157(m, b+3552, b+496, 641704, 5457120)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cM
	Fn10157(m, b+1376, b+480, 684184, 5457192)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dX
	bt = Fn10113(m, be+8597, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bt)
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cR
	Fn4506(m, b+1328, b+464, b+448, b+432)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cS
	if z == 0 {
		goto w
	}
	if z != 7 {
		goto U
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(dY) == 0 {
		goto w
	}
U:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(l1)
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ap
	dZ = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dZ
	if ap != 6 {
		goto V
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cW
	Fn8778(m, b+1072, b+336)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aq+-1) {
		goto W
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto x
	}
y:
	n = Fn10049(m, bf, 72)
	a = m.M
	o = j + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	N = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	df = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dg
	Fn10109(m, n, N, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(n)
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aw
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	Fn9302(m, b+3552, b+208, b+192, b+176)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dl
X:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
Y:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dt
	Fn9901(m, b+3552, b+160, b+144, b+128)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e = L
	goto M
A:
	if w == 0 {
		goto c
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	ba = Fn10003(m, b+672)
	a = m.M
	if ba == 0 {
		goto c
	}
	goto r
l:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if du != 0 {
		goto Z
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		goto c
	}
Z:
	Fn10117(m)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dw
	Fn9116(m, b+3552, b+576)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
N:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	Fn9207(m, b+3552, b+608)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cv
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	u = j + base.I32_trunc_sat_f64_u(dV)
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bk) < 3 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(bl) <= 2 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+bm)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
n:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(am+-1) {
		goto ab
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto o
	}
	goto l
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(H)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cq
	Fn9424(m, b+3552, b+560, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	y = cr
	A = dU
	goto t
O:
	if h&4398046511104 == 0 {
		goto ac
	}
	J = b + 3552
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	dT = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	x = cp
	aH = dT
ad:
	if base.I32_wrap_i64(x) != 0 {
		y = x
		A = aH
		goto t
	}
	goto d
ac:
	x = int64(uint64(h)>>43) & 255
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto ad
m:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = al
	goto n
aa:
	if i&4398046511104 != 0 {
		K = b + 1088
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto n
o:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cz
	L = e
	goto P
ab:
	if am == 0 {
		goto o
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cx
	bn = Fn10003(m, b+592)
	a = m.M
	if bn != 0 {
		goto l
	}
	goto o
w:
	Fn10017(m, 42, 97192)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96968)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96968)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cF
	Fn10157(m, b+3552, b+528, 46288, 5457048)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto T
V:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	Fn10157(m, b+1216, b+416, 207472, 6290232)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = de
	Fn9876(m, b+1264, b+400, b+384, b+368, b+352)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto Y
x:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	Fn10157(m, b+1232, b+304, 207472, 5459712)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	Fn9876(m, b+1248, b+288, b+272, b+256, b+240)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto X
W:
	if aq == 0 {
		goto y
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	bv = Fn10003(m, b+320)
	a = m.M
	if bv == 0 {
		goto y
	}
	goto x
e:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	Fn4526(m, b+3552, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto s
B:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	bH = Fn10149(m, b+96, b+80)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		goto s
	}
	goto e
	goto e
}
func Fn4686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, aQ, O, c, n, aR, o, B, aS, P, Q, R, aT, aU int32
	var p, q, S, aV, aW, aX, r, C, aY, T, U, V, aZ, a0, a1, W int32
	var a2, a3, a4, a5, a6, s, D, a7, X, Y, Z, a8, a9, ba, aa, bb int32
	var bc, bd, be, bf, bg, ab, t, bh, u, E, bi, ac, ad, ae, bj, bk int32
	var bl, af, bm, bn, bo, ag, v, bp, w, F, bq, ah, ai, aj, br, bs int32
	var bt, bu, ak, bv, bw, bx, al, x, by, y, G, bz, am, an, ao, bA int32
	var bB, bC, bD, bE, bF int32
	var d, bG, bH, bI, bJ, H, bK, bL, bM, bN, f, bO, ap, aq, bP, bQ int64
	var bR, bS, bT, bU, bV, ar, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, as, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, z, cr, cs, ct, cu, cv, cw, at, cx, cy int64
	var cz, cA, cB, cC, cD, cE, au, cF, cG, cH, cI, cJ, av, cK, cL, cM int64
	var cN, aw, cO, i, cP, cQ, cR, cS, cT, cU, ax, cV, cW, cX, cY, ay int64
	var cZ, az, aA, c0, c1, c2, c3, c4, aB, c5, c6, c7, c8, aC, c9, j int64
	var da, db, dc, dd, de, df, aD, I, dg, dh, di, dj, dk, dl, aE, dm int64
	var dn, do, aF, dp, aG, aH, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, A, g int64
	var dC, dD, dE, dF, aI, e, dG, J, dH, dI, K, dJ, aJ, aK, dK, dL float64
	var dM, L, dN, aL, dO, k, dP, dQ, dR, dS, N, dT, aM, dU, l, dV float64
	var dW, dX, aN, dY, h float64
	aO = m.G0
	b = aO - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aP-(b+928)) < 131073 {
		goto i
	}
	Fn8678(m, b+928)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
i:
	d = 0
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
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG == 7 {
		goto u
	}
	n = O
v:
	if n == 0 {
		o = O
		goto w
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aR
w:
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[53])))
	if int32(uint32(B)>>16) != o {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	P = c + aS
	Q = B & 65535
	R = Q << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	dD = *(*float64)(unsafe.Add(a, uint32(P+R+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dD
x:
	H = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	bK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bK
	if H == 0 {
		goto k
	}
	if H != 7 {
		goto y
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto k
	}
y:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bM
	Fn10157(m, b+880, b+656, 125312, 3232104)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	f = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	dF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bO == 7 {
		goto z
	}
	p = 0
A:
	q = c + p
	aI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	e = float64(2)
B:
	S = Fn10115(m, 281416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(S)
	aV = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	if aV == 0 {
		goto C
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	Fn10157(m, b+848, b+640, 206696, 3232176)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bQ
	if p != 0 {
		goto D
	}
	r = 0
E:
	if r == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+3232248+r<<2&28)))
	if int32(uint32(C)>>16) != r {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	T = c + aY
	U = C & 65535
	V = U << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bR
	dG = *(*float64)(unsafe.Add(a, uint32(T+V+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dG
F:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = e
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ar
	if f != ar {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(e, aI)
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if a1 != 195 {
		goto e
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if b0 != 1 {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_ge(J, float64(0)) == 0 {
		goto e
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+816))
	W = c + base.I32_trunc_sat_f64_u(dH)
	a2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.F64_lt(J, base.F64_convert_i32_s(a2)) == 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(W+base.I32_trunc_sat_f64_u(J))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(a3)
I:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ca
	Fn9870(m, b+752, b+544, b+528, b+512)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cc
J:
	at = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(at+-1) {
		goto K
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto m
	}
n:
	ab = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cz == 7 {
		goto L
	}
	t = ab
M:
	if t == 0 {
		u = ab
		goto N
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bh
N:
	if u == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[54])))
	if int32(uint32(E)>>16) != u {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ac = c + bi
	ad = E & 65535
	ae = ad << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cA
	dL = *(*float64)(unsafe.Add(a, uint32(ac+ae+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dL
O:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	if f != au {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	dM = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(e, dM)
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bl != 195 {
		goto f
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cJ != 1 {
		goto f
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_ge(L, float64(0)) == 0 {
		goto f
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+912))
	af = c + base.I32_trunc_sat_f64_u(dN)
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(L, base.F64_convert_i32_s(bm)) == 0 {
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(L))+4)))
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = av
	aL = base.F64_convert_i32_u(bn)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aL
	i = av
	k = aL
R:
	ag = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l1)))
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cP == 7 {
		goto S
	}
	v = ag
T:
	if v == 0 {
		w = ag
		goto U
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bp
U:
	if w == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[55])))
	if int32(uint32(F)>>16) != w {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ah = c + bq
	ai = F & 65535
	aj = ai << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cQ
	dQ = *(*float64)(unsafe.Add(a, uint32(ah+aj+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dQ
V:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ax
	if f != ax {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	dR = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_add(e, dR)
X:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	dS = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(dS, float64(1))
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bu != 195 {
		goto g
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if c4 != 1 {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ge(N, float64(0)) == 0 {
		goto g
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ak = c + base.I32_trunc_sat_f64_u(dT)
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(N, base.F64_convert_i32_s(bv)) == 0 {
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(N))+4)))
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aB
	aM = base.F64_convert_i32_u(bw)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aM
	l = aM
	j = aB
Z:
	if i != 1 {
		goto aa
	}
	if base.F64_eq(k, float64(58)) != 0 {
		goto q
	}
b:
	al = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l1)))
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if da == 7 {
		goto ab
	}
	x = al
ac:
	if x == 0 {
		y = al
		goto ad
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = by
ad:
	if y == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[56])))
	if int32(uint32(G)>>16) != y {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	am = c + bz
	an = G & 65535
	ao = an << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = db
	dW = *(*float64)(unsafe.Add(a, uint32(am+ao+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dW
ae:
	de = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aD
	if f != aD {
		goto af
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	dX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aN = base.F64_add(e, dX)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aN
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	dY = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_add(dY, float64(12))
ah:
	du = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	Fn9874(m, b+688, b+48, b+32, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	bF = Fn10129(m, b, 281448, 12)
	a = m.M
	if bF == 0 {
		goto ai
	}
	g = 1
	h = base.F64_add(e, float64(12))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2976
	return
a:
	return
u:
	n = base.I32_trunc_sat_f64_u(dC)
	goto v
j:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	Fn9162(m, b+752, b+672, 245536, 3232032)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto x
k:
	Fn10017(m, 42, 96968)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	p = base.I32_trunc_sat_f64_u(dF)
	goto A
C:
	if p != 0 {
		goto aj
	}
	s = 0
ak:
	if s == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3232320+s<<2&28)))
	if int32(uint32(D)>>16) != s {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	X = c + a7
	Y = D & 65535
	Z = Y << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cd
	dI = *(*float64)(unsafe.Add(a, uint32(X+Z+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dI
al:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = as
	if f != as {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(e, aI)
an:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ba != 195 {
		goto h
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cm != 1 {
		goto h
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_ge(K, float64(0)) == 0 {
		goto h
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aa = c + base.I32_trunc_sat_f64_u(dJ)
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(K, base.F64_convert_i32_s(bb)) == 0 {
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aa+base.I32_trunc_sat_f64_u(K))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bc)
ao:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	Fn8730(m, b+752, b+416, b+400, b+384)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cw
	goto J
D:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	r = aX
	goto E
l:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bT
	Fn9162(m, b+752, b+624, 45304, 3232248)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto F
G:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	Fn9558(m, b+784, b+608, b+592)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto H
e:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	Fn9869(m, b+768, b+576, b+560)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto I
aj:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	s = a6
	goto ak
s:
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cf
	Fn9162(m, b+752, b+496, 45304, 3232320)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto al
am:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cl
	Fn9558(m, b+832, b+480, b+464)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto an
h:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	Fn9869(m, b+816, b+448, b+432)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto ao
m:
	e = base.F64_add(e, float64(1))
	goto B
K:
	if at == 0 {
		goto n
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	bf = Fn10003(m, b+368)
	a = m.M
	if bf == 0 {
		goto n
	}
	goto m
L:
	t = base.I32_trunc_sat_f64_u(dK)
	goto M
o:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cC
	Fn9162(m, b+752, b+352, 45304, 3232392)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto O
P:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cI
	Fn9558(m, b+864, b+336, b+320)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto Q
f:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cN
	Fn9869(m, b+752, b+304, b+288)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aw
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cO
	dO = *(*float64)(unsafe.Add(a, uint32(b)+848))
	i = aw
	k = dO
	goto R
S:
	v = base.I32_trunc_sat_f64_u(dP)
	goto T
p:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	Fn9162(m, b+752, b+272, 45304, 3232464)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto V
ap:
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn9558(m, b+752, b+224, b+208)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c3
	goto Y
W:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cY
	Fn9558(m, b+752, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ay
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cZ
	if ay != 1 {
		goto ap
	}
	goto X
g:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	Fn9869(m, b+752, b+192, b+176)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c9
	dU = *(*float64)(unsafe.Add(a, uint32(b)+832))
	l = dU
	j = aC
	goto Z
q:
	if j != 1 {
		goto aq
	}
	if base.F64_ne(l, float64(58)) != 0 {
		goto b
	}
ar:
	g = 1
	h = base.F64_add(e, float64(2))
	goto c
aa:
	if base.I32_wrap_i64(i) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(k) != 58 {
		goto b
	}
	goto q
aq:
	if base.I32_wrap_i64(j) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) != 58 {
		goto b
	}
	goto ar
ab:
	x = base.I32_trunc_sat_f64_u(dV)
	goto ac
r:
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dd
	Fn9162(m, b+752, b+160, 45304, 3232536)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ae
as:
	aG = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	dq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn9558(m, b+752, b+80, b+64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dt
	goto ah
af:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	Fn9558(m, b+752, b+144, b+128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	dk = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dl
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	dm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	Fn9558(m, b+752, b+112, b+96)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	dp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dp
	if aF != 1 {
		goto as
	}
	goto ag
ai:
	if i != 1 {
		goto at
	}
	if base.F64_eq(k, float64(58)) != 0 {
		goto t
	}
d:
	g = 2
	h = float64(0)
	goto c
t:
	A = 1
	if j != A {
		goto au
	}
	if base.F64_eq(l, float64(58)) != 0 {
		goto d
	}
	g = A
	h = e
	goto c
at:
	if base.I32_wrap_i64(i) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) != 58 {
		goto d
	}
	goto t
au:
	if base.I32_wrap_i64(j) != 1 {
		g = A
		h = e
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 58 {
		g = A
		h = e
		goto c
	}
	goto d
	goto d
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a9, b, ba, bb, S, c, e, bc, f, x, bd, T, U, V, be, bf int32
	var W, g, bg, h, y, bh, X, Y, Z, bi, bj, bk, bl, aa, i, bm int32
	var j, z, bn, ab, ac, ad, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var ae, k, by, l, A, bz, af, ag, ah, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, ai, n, bK, o, B, bL, aj, ak, al, bM, bN, bO, bP int32
	var bQ, bR, am, p, bS, q, C, bT, an, ao, ap, bU, bV, bW, bX, aq int32
	var r, bY, s, D, bZ, ar, as, at, b0, b1, au, t, b2, u, E, b3 int32
	var av, aw, ax, b4, b5, b6, b7, b8, b9 int32
	var d, ca, cb, cc, cd, ce, cf, F, G, ay, az, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, H, I, v, w, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, J, K, cA, cB, cC, cD, aA, aB, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, aC, aD, cM, cN, cO, cP, cQ, cR, cS, cT, aE, aF, cU int64
	var cV, aG, cW, cX, cY, cZ, c0, c1, c2, c3, aH, aI, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, aJ, aK, aL, dd, de, aM, aN, aO, df, dg, dh int64
	var di, aP, aQ, dj, dk, aR, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var L, N, aS, aT, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, aU, aV int64
	var dF, dG, dH, dI, aW, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, O int64
	var P, aX, aY, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, aZ, a0, d7, d8, d9, ea, eb, ec, ed, ee, Q, R, a1, a2, ef int64
	var eg, eh, ei int64
	var ej, ek, el, em, en, eo, a3, a4, ep, eq, a5, a6, er, es, a7, a8 float64
	var et, eu, ev, ew, ex, ey float64
	a9 = m.G0
	b = a9 - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ba-(b+1360)) < 131073 {
		goto d
	}
	Fn8678(m, b+1360)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cb
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = *(*float64)(unsafe.Add(a, uint32(l1)))
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cc == 7 {
		goto r
	}
	e = S
s:
	if e == 0 {
		f = S
		goto t
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bc
t:
	if f == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(x)>>16) != f {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	T = c + bd
	U = x & 65535
	V = U << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cd
	ek = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ek
u:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = F
	ay = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ay
	Fn9870(m, b+1200, b+944, b+928, b+912)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cl
	W = 0
	el = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cm == 7 {
		goto v
	}
	g = W
w:
	if g == 0 {
		h = W
		goto x
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bg
x:
	if h == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[58])))
	if int32(uint32(y)>>16) != h {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	X = c + bh
	Y = y & 65535
	Z = Y << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cn
	em = *(*float64)(unsafe.Add(a, uint32(X+Z+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = em
y:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = H
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = I
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cq
	Fn9876(m, b+1280, b+880, b+864, b+848, b+832)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bk == 0 {
		goto z
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cv
	Fn9166(m, b+1264, b+816, 111736, b+800, 3137928, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aa = 0
	en = *(*float64)(unsafe.Add(a, uint32(l1)))
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cw == 7 {
		goto A
	}
	i = aa
B:
	if i == 0 {
		j = aa
		goto C
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bm
C:
	if j == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[59])))
	if int32(uint32(z)>>16) != j {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ab = c + bn
	ac = z & 65535
	ad = ac << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cx
	eo = *(*float64)(unsafe.Add(a, uint32(ab+ad+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eo
D:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	Fn10157(m, b+1312, b+768, 261760, 3138072)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	Fn10157(m, b+1200, b+752, 111736, 3138144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	Fn10157(m, b+1200, b+736, 368, 3138216)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	Fn10157(m, b+1248, b+720, 111736, 3138288)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cJ
	Fn10157(m, b+1232, b+704, 128032, 3138360)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cL
	Fn10157(m, b+1216, b+688, 128016, 3138432)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aC
	aD = 4665734161758158848
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cT
	Fn9933(m, b+1200, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aE
	aF = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aF
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	Fn9906(m, b+1120, b+592, b+576)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(aG+-1) {
		goto E
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto h
	}
i:
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aJ == 0 {
		goto F
	}
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aK
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aL
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	Fn9166(m, b+1344, b+464, 127936, b+448, 3138648, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aM = aJ
G:
	if base.I32_wrap_i64(aM) == 0 {
		goto H
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aN
	aO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aO
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn9166(m, b+1200, b+432, 157488, b+416, 3138720, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = di
	aP = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aQ
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	Fn9906(m, b+1056, b+400, b+384)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aR+-1) {
		goto I
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto j
	}
b:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aU
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn9166(m, b+1200, b+256, 157584, b+240, 3138936, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dI
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aW+-1) {
		goto J
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto c
	}
k:
	aq = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d3 == 7 {
		goto K
	}
	r = aq
L:
	if r == 0 {
		s = aq
		goto M
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bY
M:
	if s == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[60])))
	if int32(uint32(D)>>16) != s {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ar = c + bZ
	as = D & 65535
	at = as << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d4
	ew = *(*float64)(unsafe.Add(a, uint32(ar+at+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ew
N:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	Fn9881(m, b+1200, b+96, b+80)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ea
	au = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l1)))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eb == 7 {
		goto O
	}
	t = au
P:
	if t == 0 {
		u = au
		goto Q
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b2
Q:
	if u == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[61])))
	if int32(uint32(E)>>16) != u {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	av = c + b3
	aw = E & 65535
	ax = aw << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ec
	ey = *(*float64)(unsafe.Add(a, uint32(av+ax+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ey
n:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	a1 = 4681625403314405376
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		m.G0 = b + 3408
		return
	}
a:
	return
r:
	e = base.I32_trunc_sat_f64_u(ej)
	goto s
e:
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cf
	Fn9162(m, b+1200, b+960, 267928, 3137784)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto u
v:
	g = base.I32_trunc_sat_f64_u(el)
	goto w
f:
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cp
	Fn9162(m, b+1200, b+896, 277784, 3137856)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto y
R:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i = base.I32_trunc_sat_f64_u(en)
	goto B
g:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	Fn9162(m, b+1200, b+784, 268120, 3138000)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto D
h:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cZ
	ae = 0
	ep = *(*float64)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c0 == 7 {
		goto U
	}
	k = ae
V:
	if k == 0 {
		l = ae
		goto W
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = by
W:
	if l == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[62])))
	if int32(uint32(A)>>16) != l {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	af = c + bz
	ag = A & 65535
	ah = ag << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c1
	eq = *(*float64)(unsafe.Add(a, uint32(af+ah+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eq
X:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	Fn9881(m, b+1200, b+528, b+512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c7
	bC = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bC == 0 {
		goto T
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = db
	Fn9166(m, b+1296, b+496, 127936, b+480, 3138576, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aM = dc
	goto G
E:
	if aG == 0 {
		goto i
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cX
	bx = Fn10003(m, b+560)
	a = m.M
	if bx == 0 {
		goto i
	}
	goto h
U:
	k = base.I32_trunc_sat_f64_u(ep)
	goto V
o:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c3
	Fn9162(m, b+1200, b+544, 277256, 3138504)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto X
j:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dq
	ai = 0
	er = *(*float64)(unsafe.Add(a, uint32(l1)))
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dr == 7 {
		goto Y
	}
	n = ai
Z:
	if n == 0 {
		o = ai
		goto aa
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bK
aa:
	if o == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[63])))
	if int32(uint32(B)>>16) != o {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aj = c + bL
	ak = B & 65535
	al = ak << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ds
	es = *(*float64)(unsafe.Add(a, uint32(aj+al+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = es
ab:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = L
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aS
	aT = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dv
	Fn9870(m, b+1200, b+336, b+320, b+304)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dy
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bO == 0 {
		goto S
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
	Fn9166(m, b+1200, b+288, 157488, b+272, 3138864, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dE
	goto b
I:
	if aR == 0 {
		goto b
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dm
	bJ = Fn10003(m, b+368)
	a = m.M
	if bJ == 0 {
		goto b
	}
	goto j
Y:
	n = base.I32_trunc_sat_f64_u(er)
	goto Z
p:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = du
	Fn9162(m, b+1200, b+352, 277016, 3138792)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ab
c:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dO
	am = 0
	et = *(*float64)(unsafe.Add(a, uint32(l1)))
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dP == 7 {
		goto ac
	}
	p = am
ad:
	if p == 0 {
		q = am
		goto ae
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bS
ae:
	if q == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[64])))
	if int32(uint32(C)>>16) != q {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	an = c + bT
	ao = C & 65535
	ap = ao << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dQ
	eu = *(*float64)(unsafe.Add(a, uint32(an+ap+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eu
af:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = O
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aX
	aY = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dT
	Fn9870(m, b+1200, b+192, b+176, b+160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dW
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bW == 0 {
		goto R
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d0
	Fn9166(m, b+1200, b+144, 157584, b+128, 3139080, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d2
	goto k
J:
	if aW == 0 {
		goto c
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dK
	bR = Fn10003(m, b+224)
	a = m.M
	if bR != 0 {
		goto k
	}
	goto c
ac:
	p = base.I32_trunc_sat_f64_u(et)
	goto ad
q:
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dS
	Fn9162(m, b+1200, b+208, 277016, 3139008)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto af
K:
	r = base.I32_trunc_sat_f64_u(ev)
	goto L
l:
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d6
	Fn9162(m, b+1200, b+112, 268064, 3139152)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto N
O:
	t = base.I32_trunc_sat_f64_u(ex)
	goto P
m:
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	Fn9162(m, b+1200, b+64, 245008, 3139224)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aM, a, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, v, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, w, bq, j, h, x, k int32
	var l, d, y, br, bs, z, bt, bu, bv, bw, A, B, bx, by, bz, i int32
	var g, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var c, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, C, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, D, E int64
	var cc, cd, F, ce, cf, cg, ch, G, ci, cj, H, ck, cl, cm, I, cn int64
	var co, J, K, L, N, cp, cq, cr, cs, O, P, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, Q, R, cP, cQ, S, cR, cS, cT, cU, n, o, cV, cW, cX, cY int64
	var T, U, cZ, c0, c1, c2, V, W, c3, c4, c5, c6, X, c7, c8, c9 int64
	var da, db, dc, Y, Z, dd, de, aa, df, ab, ac, dg, dh, ad, ae, e int64
	var di, dj, f, af, ag, dk, dl, dm, dn, do, ah, ai, dp, aj, dq, dr int64
	var ds, ak, al, dt, du, p, q, r, s, dv, dw, dx, dy, dz, dA, am int64
	var an, dB, dC, ao, dD, dE, dF, dG, t, u, ap, aq, ar, as, dH, dI int64
	var at, au, dJ, dK, dL, dM, av int64
	var aw, ax, ay, az, aA, aB, dN, aC, aD, aE, aF, dO, aG, aH, dP, dQ float64
	var aI, aJ, aK, aL float64
	aM = m.G0
	a = aM - 3648
	m.G0 = a
	if 33030144 <= uint32(a+1600) {
		goto n
	}
	aN = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aN-(a+1600)) < 131073 {
		goto n
	}
	Fn8678(m, a+1600)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	bK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bL
	Fn10157(m, a+1584, a+1152, 268120, 3688008)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bN
	Fn10157(m, a+1568, a+1136, 430168, 3688080)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bP
	Fn10157(m, a+1552, a+1120, 430136, 3688152)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bR
	Fn10157(m, a+1536, a+1104, 430200, 3688224)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bT
	Fn10157(m, a+1520, a+1088, 183536, 3688296)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b1
	Fn9876(m, a+1312, a+1072, a+1056, a+1040, a+1024)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(C+-1) {
		goto t
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto e
	}
c:
	av = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(b, uint32(l0))) = av
	m.G0 = a + 3648
	return
a:
	return
e:
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b5
	Fn10157(m, a+1504, a+992, 211104, 3688368)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b9
	Fn9881(m, a+1296, a+976, a+960)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cb
	Fn10157(m, a+1296, a+944, 105664, 3688440)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = D
	cc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cd
	Fn9881(m, a+1280, a+928, a+912)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if 1 < uint64(F+-1) {
		goto u
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto o
	}
d:
	cN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cO
	Fn10157(m, a+1296, a+592, 103912, 3688800)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = Q
	cP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cQ
	Fn9881(m, a+1248, a+576, a+560)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(S+-1) {
		goto v
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto p
	}
b:
	dz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dA
	Fn10157(m, a+1296, a+160, 107568, 3689304)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = am
	dB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dC
	Fn9881(m, a+1184, a+144, a+128)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	if 1 < uint64(ao+-1) {
		goto w
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto f
	}
	goto c
t:
	if C == 0 {
		goto e
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b3
	aV = Fn10003(m, a+1008)
	b = m.M
	if aV != 0 {
		goto c
	}
	goto e
o:
	cg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ch
	Fn10157(m, a+1488, a+880, 429968, 3688512)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(G+-1) {
		goto x
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		goto g
	}
y:
	cH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cI
	Fn10157(m, a+1472, a+848, 429968, 3688728)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cM
	Fn9881(m, a+1296, a+832, a+816)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
u:
	if F == 0 {
		goto d
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cf
	a0 = Fn10003(m, a+896)
	b = m.M
	if a0 == 0 {
		goto d
	}
	goto o
g:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(l1)
	a3 = *(*int32)(unsafe.Add(b, _consts[0]))
	v = a3 + l1
	H = int64(*(*uint8)(unsafe.Add(b, uint32(v)+16)))
	dN = *(*float64)(unsafe.Add(b, uint32(v)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = H
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ck
	Fn10157(m, a+1440, a+800, 429968, 3688584)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(a)+1448))
	if a5 != 6 {
		goto z
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cm
	Fn8778(m, a+1264, a+720)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(I+-1) {
		goto A
	}
	aC = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto q
	}
r:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cC
	Fn9881(m, a+1296, a+624, a+608)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cE
B:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cG
	goto d
x:
	if G == 0 {
		goto g
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cj
	a2 = Fn10003(m, a+864)
	b = m.M
	if a2 != 0 {
		goto y
	}
	goto g
z:
	O = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = O
	Fn10157(m, a+1328, a+784, 96720, 6212904)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cy
	Fn9870(m, a+1424, a+768, a+752, a+736)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
q:
	J = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = J
	Fn10157(m, a+1376, a+688, 96720, 3688656)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = N
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cs
	Fn9870(m, a+1408, a+672, a+656, a+640)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto B
A:
	if I == 0 {
		goto r
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = co
	a6 = Fn10003(m, a+704)
	b = m.M
	if a6 == 0 {
		goto r
	}
	goto q
p:
	cT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cU
	Fn10157(m, a+1296, a+528, 268120, 3688872)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = n
	Fn10157(m, a+1456, a+512, 430216, 3688944)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cY
	Fn10157(m, a+1296, a+496, 430136, 3689016)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = U
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = T
	Fn9870(m, a+1344, a+480, a+464, a+448)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if V == 0 {
		goto C
	}
	if V != 7 {
		goto s
	}
	dO = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	if base.I32_trunc_sat_f64_u(dO) != 0 {
		goto s
	}
C:
	W = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = W
D:
	X = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if 1 < uint64(X+-1) {
		goto E
	}
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto b
	}
F:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = da
	bn = Fn10129(m, a+400, 132904, 5)
	b = m.M
	if bn != 0 {
		goto b
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dc
	bo = Fn10129(m, a+384, 147544, 5)
	b = m.M
	if bo != 0 {
		goto b
	}
	Y = 4683884624831578112
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Z
	dd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Z
	Fn9900(m, a+1296, a+368, a+352)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aa
	df = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = df
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ab
	w = 0
	ac = aa & 4294967295
	if ac == 72 {
		j = w
		goto G
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dh
	Fn9115(m, a+1296, a+336)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ad
	Fn10116(m, a+320)
	b = m.M
	dP = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	j = base.I32_trunc_sat_f64_u(dP)
G:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	x = base.I32_trunc_sat_f64_u(dQ)
	k = h + x
	l = h + j
	d = w
H:
	if ac != 72 {
		goto I
	}
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	if y <= d {
		goto h
	}
	if uint32(y) <= uint32(d) {
		goto i
	}
	br = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(br) <= uint32(d) {
		goto i
	}
	bs = *(*int32)(unsafe.Add(b, uint32(k)+4))
	e = *(*int64)(unsafe.Add(b, uint32(h+bs+d<<3)))
	if e == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(e) {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = e
j:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ai
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dp
	if base.I32_wrap_i64(ai) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(x)
	aj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aj
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dq
	Fn9424(m, a+1296, a+256, d)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ds
K:
	i = d + 1
	g = a + 1424
k:
	ak = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ak
	dt = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = du
	Fn10157(m, a+1296, a+240, 263232, 3689160)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = p
	Fn10157(m, a+1296, a+224, 430240, 3689232)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dy
	Fn9870(m, a+1296, a+208, a+192, a+176)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = i
	goto H
v:
	if S == 0 {
		goto b
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cS
	bg = Fn10003(m, a+544)
	b = m.M
	if bg == 0 {
		goto b
	}
	goto p
s:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c4
	Fn10157(m, a+1392, a+432, 139696, 3689088)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c6
	goto D
E:
	if X == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c8
	bm = Fn10003(m, a+416)
	b = m.M
	if bm == 0 {
		goto b
	}
	goto F
i:
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ah
	goto j
h:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if dm != 0 {
		goto L
	}
	if j == 0 {
		goto b
	}
L:
	Fn10117(m)
	b = m.M
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = do
	Fn9116(m, a+1296, a+272)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
I:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dj
	Fn9207(m, a+1360, a+304)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(bu) < 3 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(bv) <= 2 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(b, uint32(l)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+bw)+16))
	if f == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(f) {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = f
m:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if 1 < uint64(ag+-1) {
		goto N
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		i = d
		g = a + 1360
		goto k
	}
	goto h
J:
	if e&4398046511104 != 0 {
		z = a + 1296
		*(*int64)(unsafe.Add(b, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto j
l:
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = af
	goto m
M:
	if f&4398046511104 != 0 {
		A = a + 1200
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto m
N:
	B = a + 1360
	if ag == 0 {
		i = d
		g = B
		goto k
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dl
	bx = Fn10003(m, a+288)
	b = m.M
	if bx == 0 {
		i = d
		g = B
		goto k
	}
	goto h
f:
	dF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dG
	Fn10157(m, a+1296, a+96, 263232, 3689376)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn10157(m, a+1296, a+80, 430240, 3689448)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ap
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ar
	as = 4684122119343177728
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = as
	dH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	dI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dH
	Fn9900(m, a+1296, a+64, a+48)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = au
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dM
	*(*int64)(unsafe.Add(b, uint32(a))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = at
	Fn9870(m, a+1296, a+32, a+16, a)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
w:
	if ao == 0 {
		goto c
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dE
	bF = Fn10003(m, a+112)
	b = m.M
	if bF == 0 {
		goto c
	}
	goto f
	goto f
}
func Fn5111(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bf, a, bg, bh, bi, d, j, bj, bk, N, x, O, P, Q, R, e int32
	var S, bl, bm, T, bn, y, bo, bp, bq, U, br, bs, bt, V, q, bu int32
	var r, z, bv, W, X, Y, bw, bx, Z, aa, k, ab, by, bz, bA, bB int32
	var A, p, bC, ac, B, l, bD, bE, bF, ad, bG, ae, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, af, bQ, C, bR, bS, bT, bU, bV, bW, bX, bY int32
	var ag, bZ int32
	var c, ah, ai, aj, s, ak, al, b0, b1, b2, b3, am, an, b4, b5, b6 int64
	var b7, f, b8, b9, ca, cb, g, ao, ap, cc, cd, ce, cf, cg, ch, aq int64
	var ci, cj, ck, cl, cm, cn, ar, co, cp, cq, cr, cs, as, at, au, ct int64
	var cu, cv, cw, av, cx, cy, cz, t, cA, cB, cC, cD, aw, D, cE, ax int64
	var cF, cG, ay, E, F, az, cH, cI, aA, aB, G, aC, u, h, cJ, H int64
	var aD, cK, cL, aE, aF, aG, cM, cN, cO, cP, cQ, cR, cS, cT, aH, aI int64
	var cU, cV, cW, aJ, aK, cX, cY, aL, aM, cZ, c0, c1, I, i, aN, J int64
	var c2, aO, c3, c4, aP, n, o, K, c5, c6, c7, c8, aQ, c9, da, aR int64
	var aS, aT, aU, db, dc, dd, de, aV, aW, aX, df, dg, dh, di, aY, aZ int64
	var a0, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, a1, a2, a3 int64
	var dv, dw, dx, dy, dz, dA, a4, a5, a6, a7, a8, dB, dC, dD, dE int64
	var dF, dG, dH, dI, a9, ba, dJ, dK, dL, dM, dN, dO, dP, dQ, bb, dR float64
	var dS, bc, dT, dU, dV, dW, dX, L, dY, v, w, bd, be float64
	bf = m.G0
	a = bf - 3600
	m.G0 = a
	if 33030144 <= uint32(a+1536) {
		goto k
	}
	bg = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bg-(a+1536)) < 131073 {
		goto k
	}
	Fn8678(m, a+1536)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ah
	ai = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ai
	aj = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	Fn9121(m, a+1520, a+800, a+784, a+768)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	j = d + l1
	dF = *(*float64)(unsafe.Add(b, uint32(j)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = dF
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = s
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(j)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ak
	dG = *(*float64)(unsafe.Add(b, uint32(j)+uint32(_consts[65])))
	al = int64(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = al
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = dG
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	b2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = al
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = b1
	Fn9876(m, a+1472, a+752, a+736, a+720, a+704)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = am
	an = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1480)))
	if an == 72 {
		goto w
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = b5
	Fn9115(m, a+1456, a+688)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = b7
	Fn10116(m, a+672)
	b = m.M
w:
	dH = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	N = base.I32_trunc_sat_f64_u(dH)
	x = d + N
	O = a + 912
	P = a + 960
	Q = a + 1008
	R = a + 1056
	e = 0
l:
	if an != 72 {
		goto x
	}
	S = *(*int32)(unsafe.Add(b, uint32(x)))
	if S <= e {
		goto c
	}
	if uint32(S) <= uint32(e) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(bl) <= uint32(e) {
		goto d
	}
	bm = *(*int32)(unsafe.Add(b, uint32(x)+4))
	f = *(*int64)(unsafe.Add(b, uint32(d+bm+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = f
e:
	D = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = D
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cE
	if base.I32_wrap_i64(D) != 0 {
		ay = D
		goto z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(N)
	ax = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ax
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cF
	Fn9424(m, a+1440, a+480, e)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	ay = cG
z:
	E = ay
	A = e + 1
A:
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = bb
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = E
	p = base.I32_wrap_i64(E)
	if uint32(p+-80) < 12 {
		aE = F
		goto m
	}
	az = 0
	if p == 72 {
		u = az
		goto n
	}
	if p == 195 {
		u = az
		goto n
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cI
	Fn9115(m, a+3584, a+464)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aA
	Fn10116(m, a+448)
	b = m.M
	dR = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	ac = base.I32_trunc_sat_f64_u(dR)
	G = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aC = G & 4294967295
	if aC != 0 {
		goto o
	}
	if ac != 0 {
		goto o
	}
	u = G
n:
	if p != 72 {
		aE = u
		goto m
	}
	B = base.I32_trunc_sat_f64_u(bb)
	l = d + B
	bD = *(*int32)(unsafe.Add(b, uint32(l)))
	if bD == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if bE == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(b, uint32(l)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+bF)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto B
	}
	I = 1
	L = base.F64_reinterpret_i64(h)
p:
	bN = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(bN) < 2 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(bO) <= 1 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(b, uint32(l)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bP)+8))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = i
g:
	J = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = J
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c2
	if base.I32_wrap_i64(J) != 0 {
		aP = J
		goto D
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(B)
	aO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aO
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c3
	Fn9424(m, a+1408, a+416, 1)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	aP = c4
D:
	dY = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	C = 0
	n = I
	v = L
	o = aP
	K = u
	w = dY
q:
	if K != 0 {
		goto E
	}
	if C == 0 {
		goto F
	}
E:
	Fn10117(m)
	b = m.M
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c6
	Fn9116(m, a+3584, a+240)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
F:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c8
	Fn8778(m, a+1120, a+224)
	b = m.M
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if 1 < uint64(aQ+-1) {
		goto G
	}
	bd = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto r
	}
s:
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = n
	if n&4294967167 != 67 {
		goto H
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ds
I:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a2
	*(*int64)(unsafe.Add(b, uint32(P))) = a1
	*(*int64)(unsafe.Add(b, uint32(P)+8)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = 0
	Fn10143(m, a+3584, 3, a+944)
	b = m.M
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dw
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = o
	if o&4294967167 != 67 {
		goto J
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dy
t:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a5
	*(*int64)(unsafe.Add(b, uint32(O))) = a4
	*(*int64)(unsafe.Add(b, uint32(O)+8)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = 0
	ag = a + 3584
	Fn10143(m, ag, 3, a+896)
	b = m.M
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a8
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dE
	*(*int64)(unsafe.Add(b, uint32(a))) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a7
	Fn8759(m, ag, a+32, a+16, a)
	b = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		e = A
		goto l
	}
a:
	return
d:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aw
	goto e
c:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if cf != 0 {
		goto K
	}
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	if base.I32_trunc_sat_f64_u(dJ) == 0 {
		goto L
	}
K:
	Fn10117(m)
	b = m.M
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ch
	Fn9116(m, a+3584, a+624)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
L:
	dK = *(*float64)(unsafe.Add(b, uint32(j)+uint32(_consts[67])))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = dK
	aq = int64(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aq
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ci
	Fn10157(m, a+3584, a+608, 6328, 5867592)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cj
	dL = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = dL
	V = 0
	dM = *(*float64)(unsafe.Add(b, uint32(l2)))
	ck = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if ck == 7 {
		goto M
	}
	q = V
N:
	if q == 0 {
		r = V
		goto O
	}
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(d+q)+6)))
	r = bu
O:
	if r == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(b, uint32(d+r<<2&28)+uint32(_consts[69])))
	if int32(uint32(z)>>16) != r {
		goto u
	}
	bv = *(*int32)(unsafe.Add(b, uint32(d+q)+12))
	W = d + bv
	X = z & 65535
	Y = X << 3
	cl = int64(*(*uint8)(unsafe.Add(b, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = cl
	dN = *(*float64)(unsafe.Add(b, uint32(W+Y+z&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = dN
P:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ar
	co = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = co
	if ar&4294967167 != 67 {
		goto Q
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = cq
R:
	as = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = at
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = 0
	Z = a + 3584
	Fn10143(m, Z, 3, a+848)
	b = m.M
	dO = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	ct = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	dP = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	aa = 2
	Fn9120(m, Z, aa)
	b = m.M
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cw
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	k = d + base.I32_trunc_sat_f64_u(dQ)
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(ct)
	*(*uint8)(unsafe.Add(b, uint32(k)+17)) = uint8(cu)
	*(*float64)(unsafe.Add(b, uint32(k)+32)) = dP
	*(*float64)(unsafe.Add(b, uint32(k)+24)) = dO
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[70])))
	if ab != 0 {
		goto S
	}
	by = Fn10115(m, 852672)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(by)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = av
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cz
	Fn9394(m, a+3584, a+560, 2552064, a+544)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
T:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = t
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cD
	Fn9870(m, l0, a+528, a+512, a+496)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.G0 = a + 3600
	return
x:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b9
	Fn9207(m, a+3584, a+656)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cb
	dI = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	y = d + base.I32_trunc_sat_f64_u(dI)
	bo = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(bo) < 3 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bp) <= 2 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(b, uint32(y)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+bq)+16))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = g
i:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if 1 < uint64(ap+-1) {
		goto V
	}
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto j
	}
	goto c
y:
	if f&4398046511104 != 0 {
		T = a + 3584
		*(*int64)(unsafe.Add(b, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
h:
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ao
	goto i
U:
	if g&4398046511104 != 0 {
		U = a + 1232
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
j:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	E = ce
	A = e
	goto A
V:
	if ap == 0 {
		goto j
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cd
	br = Fn10003(m, a+640)
	b = m.M
	if br != 0 {
		goto c
	}
	goto j
M:
	q = base.I32_trunc_sat_f64_u(dM)
	goto N
u:
	cm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cn
	Fn9162(m, a+3584, a+592, 214584, 5867664)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto P
Q:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cs
	Fn9072(m, a+3584, a+576)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto R
S:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(ab)
	goto T
v:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	dW = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	if ae != 67 {
		goto W
	}
	aJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aK
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aK
	Fn9060(m, a+3584, a+272, a+256)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
X:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	dX = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	C = 0
	n = cW
	v = dW
	o = c1
	K = aE
	w = dX
	goto q
Y:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aI
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aI
	Fn9060(m, a+3584, a+336, a+320)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto v
o:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cP
	Fn9207(m, a+3584, a+400)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	dU = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	Fn9207(m, a+3584, a+384)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	dV = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	C = base.B2i32(aC == 0) | base.B2i32(ac != 0)
	n = cS
	v = dU
	o = cT
	K = G
	w = dV
	goto q
m:
	ae = p & -129
	if ae == 67 {
		goto Y
	}
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aF
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aG
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aG
	Fn9878(m, a+3584, a+368, a+352)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto v
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(B)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aD
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cK
	Fn9424(m, a+3584, a+432, 0)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	dT = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	I = cL
	L = dT
	goto p
B:
	if h&4398046511104 == 0 {
		goto Z
	}
	ad = a + 3584
	*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	dS = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	H = cJ
	bc = dS
aa:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		L = bc
		goto p
	}
	goto b
Z:
	H = int64(uint64(h)>>43) & 255
	bc = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto aa
W:
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aL
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aM
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aM
	Fn9878(m, a+3584, a+304, a+288)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto X
f:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = aN
	goto g
C:
	if i&4398046511104 != 0 {
		af = a + 3584
		*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
r:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aS
	aT = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aU
	Fn9303(m, a+1392, a+192, a+176, 1512546099)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = n
	if n&4294967167 != 67 {
		goto ab
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dc
ac:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aW
	*(*int64)(unsafe.Add(b, uint32(R))) = aV
	*(*int64)(unsafe.Add(b, uint32(R)+8)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = 0
	Fn10143(m, a+1360, 3, a+1040)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3584)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = o
	if o&4294967167 != 67 {
		goto ad
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = dg
ae:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aZ
	*(*int64)(unsafe.Add(b, uint32(Q))) = aY
	*(*int64)(unsafe.Add(b, uint32(Q)+8)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = 0
	Fn10143(m, a+1328, 3, a+992)
	b = m.M
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dq
	Fn9876(m, a+3584, a+128, a+112, a+96, a+80)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = A
	goto l
G:
	if aQ == 0 {
		goto s
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = da
	bS = Fn10003(m, a+208)
	b = m.M
	if bS == 0 {
		goto s
	}
	goto r
ab:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = de
	Fn9072(m, a+1088, a+160)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto ac
ad:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = di
	Fn9072(m, a+1088, a+144)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ae
H:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = du
	Fn9072(m, a+1088, a+64)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto I
J:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dA
	Fn9072(m, a+1088, a+48)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bo, b, bp, bq, br, V, f, g, bs, h, D, bt, W, X, Y, bu int32
	var Z, bv, aa, i, bw, j, E, bx, ab, ac, ad, by, bz, bA, ae, c int32
	var k, bB, l, F, bC, af, ag, ah, bD, bE, ai, n, bF, o, G, bG int32
	var aj, ak, al, bH, am, bI, an, p, bJ, q, H, bK, ao, ap, aq, bL int32
	var ar, bM, bN, as, r, bO, s, I, bP, at, au, av, bQ, bR, bS, bT int32
	var aw, t, bU, u, J, bV, ax, ay, az, bW, bX, bY, aA, v, bZ, w int32
	var K, b0, aB, aC, aD, b1, b2, aE, x, b3, y, L, b4, aF, aG, aH int32
	var b5, b6, b7, b8, b9, ca, cb, cc, aI, z, cd, A, N, ce, aJ, aK int32
	var aL, cf, aM, B, cg, C, O, ch, aN, aO, aP, ci, cj, ck, cl, cm int32
	var e int32
	var d, aQ, cn, co, cp, cq, cr, cs, ct, aR, cu, cv, cw, cx, cy, cz int64
	var aS, aT, aU, aV, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, aW, aX, cQ, cR, cS, cT, cU, cV, P, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, Q, aY, aZ, c8, c9, da, db int64
	var dc, a0, dd, de, df, dg, dh, di, a1, a2, a3, dj, dk, dl, dm, a4 int64
	var a5, dn, do, a6, dp, dq, dr, ds, dt, du, dv, dw, R, S, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, a7, a8, dH, dI, dJ, dK, a9, dL int64
	var dM, ba, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var bb, bc, d1, d2, d3, d4, d5, d6, d7, d8, T, U, bd, be, d9, ea int64
	var eb, ec, bf, bg, ed, ee, ef, eg, eh, ei, ej, ek int64
	var bh, bi, el, em, en, eo, ep, eq, er, es, et, eu, ev, bj, bk, ew float64
	var ex, bl, ey, ez, bm, bn, eA, eB, eC, eD, eE, eF, eG, eH float64
	bo = m.G0
	b = bo - 5216
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+1120)) < 131073 {
		goto e
	}
	Fn8678(m, b+1120)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
e:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aQ+-1) {
		goto v
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l4)))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto f
	}
g:
	ae = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == 7 {
		goto w
	}
	k = ae
x:
	if k == 0 {
		l = ae
		goto y
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bB
y:
	if l == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[71])))
	if int32(uint32(F)>>16) != l {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	af = c + bC
	ag = F & 65535
	ah = ag << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cN
	eq = *(*float64)(unsafe.Add(a, uint32(af+ah+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eq
z:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aW
	Fn10157(m, b+3168, b+624, 262944, 3296688)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cQ
	er = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = er
	ai = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto A
	}
	n = ai
B:
	if n == 0 {
		o = ai
		goto C
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bF
C:
	if o == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[72])))
	if int32(uint32(G)>>16) != o {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aj = c + bG
	ak = G & 65535
	al = ak << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	am = aj + al + G&65528 + 8
	P = cS
D:
	et = *(*float64)(unsafe.Add(a, uint32(am)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c0
	Fn9870(m, b+960, b+592, b+576, b+560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c2
	an = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c3 == 7 {
		goto E
	}
	p = an
F:
	if p == 0 {
		q = an
		goto G
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bJ
G:
	if q == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[73])))
	if int32(uint32(H)>>16) != q {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ao = c + bK
	ap = H & 65535
	aq = ap << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	ar = ao + aq + H&65528 + 8
	Q = c4
H:
	ev = *(*float64)(unsafe.Add(a, uint32(ar)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ev
	aY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = db
	Fn9876(m, b+912, b+528, b+512, b+496, b+480)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(a0+-1) {
		goto I
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		goto c
	}
	e = b + 960
b:
	ej = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	m.G0 = b + 5216
	return
a:
	return
f:
	V = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto J
	}
	g = V
K:
	if g == 0 {
		h = V
		goto L
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = bs
L:
	if h == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[74])))
	if int32(uint32(D)>>16) != h {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	W = f + bt
	X = D & 65535
	Y = X << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	Z = W + Y + D&65528 + 8
	aR = cq
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	em = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = em
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cv
	Fn10157(m, b+1072, b+800, 141216, 3296472)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aa = 0
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto N
	}
	i = aa
O:
	if i == 0 {
		j = aa
		goto P
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(f+i)+6)))
	j = bw
P:
	if j == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+j<<2&28)+uint32(_consts[75])))
	if int32(uint32(E)>>16) != j {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+i)+12))
	ab = f + bx
	ac = E & 65535
	ad = ac << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cx
	eo = *(*float64)(unsafe.Add(a, uint32(ab+ad+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eo
Q:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aU
	aV = 4681741401791135744
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aV
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	Fn9876(m, b+992, b+768, b+752, b+736, b+720)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	Fn9876(m, b+3168, b+704, b+688, b+672, b+656)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = l3
	goto b
v:
	if aQ == 0 {
		goto g
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = co
	br = Fn10003(m, b+832)
	a = m.M
	if br == 0 {
		goto g
	}
	goto f
J:
	g = base.I32_trunc_sat_f64_u(el)
	goto K
k:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cs
	Fn9162(m, b+3168, b+816, 270008, 3296400)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	Z = b + 3168
	aR = ct
	goto M
N:
	i = base.I32_trunc_sat_f64_u(en)
	goto O
l:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	Fn9162(m, b+3168, b+784, 245008, 3296544)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto Q
w:
	k = base.I32_trunc_sat_f64_u(ep)
	goto x
h:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	Fn9162(m, b+3168, b+640, 245536, 3296616)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto z
A:
	n = base.I32_trunc_sat_f64_u(es)
	goto B
i:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	Fn9162(m, b+3168, b+608, 290696, 3296760)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	am = b + 3168
	P = cV
	goto D
E:
	p = base.I32_trunc_sat_f64_u(eu)
	goto F
j:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	Fn9162(m, b+3168, b+544, 268664, 3296832)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	ar = b + 3168
	Q = c7
	goto H
c:
	as = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if df == 7 {
		goto R
	}
	r = as
S:
	if r == 0 {
		s = as
		goto T
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bO
T:
	if s == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3296904+s<<2&28)))
	if int32(uint32(I)>>16) != s {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	at = c + bP
	au = I & 65535
	av = au << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dg
	ex = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ex
U:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	Fn10157(m, b+3168, b+432, 97528, 3296976)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if 33030144 <= uint32(b+3168) {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bS-(b+3168)) < 131073 {
		goto n
	}
	Fn8678(m, b+3168)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
n:
	if a3 != 1 {
		goto V
	}
	if base.F64_eq(bl, float64(34)) != 0 {
		goto o
	}
	e = b + 960
	goto b
I:
	if a0 == 0 {
		goto c
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = de
	bN = Fn10003(m, b+464)
	a = m.M
	if bN == 0 {
		goto c
	}
	e = b + 960
	goto b
W:
	Fn10017(m, 42, 96824)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96824)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	r = base.I32_trunc_sat_f64_u(ew)
	goto S
m:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = di
	Fn9162(m, b+3168, b+448, 245536, 3296904)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto U
o:
	aw = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto Y
	}
	t = aw
Z:
	if t == 0 {
		u = aw
		goto aa
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bU
aa:
	if u == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3297048+u<<2&28)))
	if int32(uint32(J)>>16) != u {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ax = c + bV
	ay = J & 65535
	az = ay << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dk
	ez = *(*float64)(unsafe.Add(a, uint32(ax+az+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ez
ab:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = do
	Fn9881(m, b+880, b+400, b+384)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(a6+-1) {
		goto ac
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto d
	}
	e = b + 960
	goto b
V:
	if base.I32_wrap_i64(a3) != 1 {
		e = b + 960
		goto b
	}
	if base.I32_trunc_sat_f64_u(bl) == 34 {
		goto o
	}
	e = b + 960
	goto b
Y:
	t = base.I32_trunc_sat_f64_u(ey)
	goto Z
p:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dm
	Fn9162(m, b+3168, b+416, 267952, 3297048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ab
d:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ds
	aA = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto ad
	}
	v = aA
ae:
	if v == 0 {
		w = aA
		goto af
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bZ
af:
	if w == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3297120+w<<2&28)))
	if int32(uint32(K)>>16) != w {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aB = c + b0
	aC = K & 65535
	aD = aC << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = du
	eB = *(*float64)(unsafe.Add(a, uint32(aB+aD+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eB
ag:
	R = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dA
	Fn9870(m, b+944, b+336, b+320, b+304)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dC
	aE = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dD == 7 {
		goto ah
	}
	x = aE
ai:
	if x == 0 {
		y = aE
		goto aj
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = b3
aj:
	if y == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3297192+y<<2&28)))
	if int32(uint32(L)>>16) != y {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aF = c + b4
	aG = L & 65535
	aH = aG << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dE
	eD = *(*float64)(unsafe.Add(a, uint32(aF+aH+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eD
ak:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	Fn10157(m, b+1056, b+272, 3152, 3297264)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if b7 == 0 {
		goto X
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dK
	Fn9166(m, b+1040, b+256, 131160, b+240, 3297336, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if b9 == 0 {
		goto W
	}
	a9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a9
	dL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dM
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	Fn9166(m, b+1088, b+224, 142880, b+208, 3297408, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dQ
	Fn9166(m, b+3168, b+192, 141216, b+176, 3297480, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dU
	Fn9907(m, b+3168, b+160)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dW
	aI = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == 7 {
		goto al
	}
	z = aI
am:
	if z == 0 {
		A = aI
		goto an
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cd
an:
	if A == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3297552+A<<2&28)))
	if int32(uint32(N)>>16) != A {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aJ = c + ce
	aK = N & 65535
	aL = aK << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dY
	eF = *(*float64)(unsafe.Add(a, uint32(aJ+aL+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eF
ao:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bb
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d4
	aM = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 7 {
		goto ap
	}
	B = aM
aq:
	if B == 0 {
		C = aM
		goto ar
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cg
ar:
	if C == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+3297624+C<<2&28)))
	if int32(uint32(O)>>16) != C {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aN = c + ch
	aO = O & 65535
	aP = aO << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d6
	eH = *(*float64)(unsafe.Add(a, uint32(aN+aP+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eH
u:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = T
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bd
	be = 4681741401791135744
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	Fn9876(m, b+3168, b+112, b+96, b+80, b+64)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bg
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ef
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn9876(m, b+3168, b+48, b+32, b+16, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
ac:
	if a6 == 0 {
		goto d
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	bY = Fn10003(m, b+368)
	a = m.M
	if bY == 0 {
		goto d
	}
	e = b + 960
	goto b
ad:
	v = base.I32_trunc_sat_f64_u(eA)
	goto ae
q:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	Fn9162(m, b+3168, b+352, 269176, 3297120)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ag
ah:
	x = base.I32_trunc_sat_f64_u(eC)
	goto ai
r:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	Fn9162(m, b+3168, b+288, 245536, 3297192)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ak
al:
	z = base.I32_trunc_sat_f64_u(eE)
	goto am
s:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	Fn9162(m, b+3168, b+144, 270008, 3297552)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto ao
ap:
	B = base.I32_trunc_sat_f64_u(eG)
	goto aq
t:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d8
	Fn9162(m, b+3168, b+128, 245008, 3297624)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn9310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, cE, b, a6, K, j, e, ao, ap, cF, a7, U, a8, a9, k, q int32
	var cG, cH, cI, ba, bb, V, bc, cJ, L, bd, aq, w, cK, be, W, cL int32
	var X, Y, bf, bg, bh, N, ar, bi, bj, as, at, bk, bl, au, x, av int32
	var bm, Z, bn, cM, aw, bo, o, cN, cO, bp, y, ax, bq, aa, br, cP int32
	var ay, bs, d, cQ, cR, cS, bt, az, O, aA, cT, cU, cV, bu, cW, bv int32
	var c, l, cX, cY, cZ, r, aB, bw, aC, bx, z, aD, c0, c1, c2, by int32
	var c3, bz, bA, bB, bC, aE, ab, f, A, P, c4, bD, c5, c6, bE, bF int32
	var bG, c7, c8, bH, c9, bI, da, B, db, bJ, bK, ac, bL, dc, p, Q int32
	var bM, dd, ad, aF, bN, C, aG, ae, de, df, dg, bO, dh, bP, af, bQ int32
	var di, aH, bR, ag, bS, n, aI, ah, R, dj, bT, dk, dl, bU, bV, bW int32
	var dm, dn, bX, do, bY, dp, dq, dr, bZ, b0, ai, b1, ds, S, b2, T int32
	var g, aJ, b3, aK, aL, b4, b5, b6, dt, du, dv, aM, dw, b7, b8, b9 int32
	var ca, cb, aj, cc, dx, D, cd, E, ce, F, ak, aN, aO, aP, cf, cg int32
	var dy, dz, aQ int32
	var h, ch, dA, aR, dB, ci, dC, dD, dE, dF, dG, aS, dH, cj, dI, dJ int64
	var dK, dL, dM, dN, dO, aT, dP, ck, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, s, cl, cm, cn, al, d1, d2, co, t, cp, d3, d4, cq int64
	var d5, d6, d7, d8, d9, ea, eb, cr, ec, ed, aU, ee, cs, ef, eg, eh int64
	var ei, ej, ek, el, em, en, u, ct, cu, cv, am, eo, ep, eq, er, es int64
	var et, eu, ev, cw, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, cx, cy, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var cz, eW, aV, aW, an, eX, G, i, aX, aY, cA, eY, aZ, a0, cB, eZ float64
	var e0, a1, e1, v, H, a2, cC, cD, I, a3, e2, a4, a5 float64
	J = 0
	h = 0
	cE = m.G0
	b = cE - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	a6 = 4
	K = Fn10106(m, J, a6)
	a = m.M
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ch
	cz = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cz
	j = Fn10106(m, J, a6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(j)
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = l2 & 1
	ap = ao & int32(uint32(l2^-1)>>3)
	if ap == J {
		w = J
		goto p
	}
	if e != 72 {
		w = J
		goto p
	}
	cF = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = a7 + base.I32_trunc_sat_f64_u(eW)
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a8 < 1 {
		o = cF
		goto b
	}
	a9 = 0
	k = a9
	q = a9
G:
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(cG) <= uint32(q) {
		L = k
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cH) <= uint32(q) {
		L = k
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dA = *(*int64)(unsafe.Add(a, uint32(a7+cI+q<<3)))
	if dA == 0 {
		L = k
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aV = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aV
	ba = k + 1
	if -1 < k {
		V = k
		goto H
	}
	if base.F64_gt(aV, float64(0)) != 0 {
		goto I
	}
	bb = 0
J:
	V = bb
H:
	if ba < k {
		goto K
	}
	bc = ba
L:
	aW = base.F64_convert_i32_s(q)
	if 2147483646 < uint32(V) {
		goto q
	}
	if base.F64_ne(aV, base.F64_convert_i32_u(V)) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aW
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aR
	dB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dB
	Fn10112(m, j, V, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aW
M:
	L = bc
h:
	bd = q + 1
	if bd < q {
		goto N
	}
	aq = bd
O:
	if aq < a8 {
		k = L
		q = aq
		goto G
	}
	w = L
p:
	if ap == 0 {
		o = w
		goto b
	}
	if uint32(e+-92) < 4294967284 {
		o = w
		goto b
	}
	an = float64(0)
	cK = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = be + base.I32_trunc_sat_f64_u(eX)
	cL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(be+(cL-X)+-4)))
	if Y < cK {
		i = an
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if -1 < bf {
		at = bf
		goto r
	}
	if 83 <= uint32(e) {
		goto P
	}
	N = 1
i:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if -1 < ar {
		goto Q
	}
	if Y < X {
		i = an
		goto c
	}
	G = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Y-X), base.F64_convert_i32_u(N)))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto s
	}
	as = base.I32_trunc_sat_f64_s(G)
R:
	if as < 0 {
		i = an
		goto c
	}
	at = as
r:
	i = base.F64_convert_i32_u(at)
c:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto t
	}
	au = base.I32_trunc_sat_f64_s(i)
S:
	if au < 1 {
		o = w
		goto b
	}
	x = w
	av = 0
	aX = float64(0)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aY = base.F64_convert_i32_s(x)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aY
	if -1 < x {
		Z = x
		goto U
	}
	if base.F64_gt(aY, float64(0)) != 0 {
		goto V
	}
	bm = 0
W:
	Z = bm
U:
	bn = x + 1
	if 2147483646 < uint32(Z) {
		goto u
	}
	if base.F64_ne(aY, base.F64_convert_i32_u(Z)) != 0 {
		goto u
	}
	cA = base.F64_convert_i32_u(av)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cA
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	dH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dH
	Fn10112(m, j, Z, b+480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cA
X:
	if bn < x {
		goto Y
	}
	aw = bn
Z:
	bo = av + 1
	if au != bo {
		x = aw
		av = bo
		aX = base.F64_add(aX, float64(1))
		goto T
	}
	o = aw
b:
	if ao == 0 {
		d = o
		goto j
	}
	if base.B2i32(e == 36)|base.B2i32(e&-129 == 67) == 0 {
		d = o
		goto j
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(cO+base.I32_trunc_sat_f64_u(eY))))
	if bp < 1 {
		d = o
		goto j
	}
	y = o
	ax = cN
	aZ = float64(0)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a0 = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a0
	if -1 < y {
		aa = y
		goto ab
	}
	if base.F64_gt(a0, float64(0)) != 0 {
		goto ac
	}
	bq = 0
ad:
	aa = bq
ab:
	br = y + 1
	if 2147483646 < uint32(aa) {
		goto v
	}
	if base.F64_ne(a0, base.F64_convert_i32_u(aa)) != 0 {
		goto v
	}
	cB = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cB
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	dP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dP
	Fn10112(m, j, aa, b+416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cB
ae:
	if br < y {
		goto af
	}
	ay = br
ag:
	bs = ax + 1
	if bp != bs {
		y = ay
		ax = bs
		aZ = base.F64_add(aZ, float64(1))
		goto aa
	}
	d = ay
j:
	dX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dY
	Fn9295(m, b+736, b+400)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if cR == 7 {
		goto ah
	}
	if d < 1 {
		E = d
		goto d
	}
	cS = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bt + j
	O = cS
	aA = bt
ai:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d0
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(cT) <= uint32(O) {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(cU) <= uint32(O) {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aA+cV)))
	if s == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(s) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
l:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cn
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	Fn9422(m, b+816, b+384, b+368)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn10112(m, base.I32_trunc_sat_f64_u(eZ), O, b+352)
	a = m.M
	bv = O + 1
	if d != bv {
		O = bv
		aA = aA + 8
		goto ai
	}
	E = d
d:
	ce = 0
	if ce < E {
		goto ak
	}
	F = ce
al:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = ak + K
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(aO) <= uint32(F) {
		aQ = ak
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(aP) <= uint32(F) {
		aQ = ak
		goto w
	}
	if uint32(aO) < uint32(aP) {
		goto am
	}
	cf = aP
an:
	cg = (cf - F) << 3
	if cg == 0 {
		goto ao
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	base.MemoryFill(m, ak+dy+F<<3, int32(0), cg)
ao:
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = dz
w:
	*(*int32)(unsafe.Add(a, uint32(aQ+K))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = cz
	m.G0 = b + 912
	return
I:
	bb = -1
	goto J
K:
	bc = 2147483647
	goto L
q:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aW
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	dC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	dG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dG
	Fn9292(m, b+848, b+592, b+576, b+560)
	a = m.M
	cJ = m.ExcPending
	if cJ == 0 {
		goto M
	}
a:
	return
N:
	aq = 2147483647
	goto O
P:
	if !(85 <= uint32(e)) {
		N = 2
		goto i
	}
	if !(87 <= uint32(e)) {
		N = 4
		goto i
	}
	if e == 90 {
		goto ap
	}
	bg = 8
aq:
	if e == 89 {
		goto ar
	}
	bh = bg
as:
	N = bh
	goto i
ap:
	bg = 4
	goto aq
ar:
	bh = 2
	goto as
s:
	if base.F64_lt(G, float64(0)) != 0 {
		goto at
	}
	bi = 2147483647
au:
	if base.F64_ne(G, G) != 0 {
		goto av
	}
	bj = bi
aw:
	as = bj
	goto R
Q:
	if ar*N+X <= Y {
		at = ar
		goto r
	}
	i = an
	goto c
at:
	bi = -2147483648
	goto au
av:
	bj = 0
	goto aw
t:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ax
	}
	bk = 2147483647
ay:
	if base.F64_ne(i, i) != 0 {
		goto az
	}
	bl = bk
aA:
	au = bl
	goto S
ax:
	bk = -2147483648
	goto ay
az:
	bl = 0
	goto aA
V:
	bm = -1
	goto W
u:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aX
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cj
	dI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	dM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dM
	Fn9292(m, b+736, b+528, b+512, b+496)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dO
	goto X
Y:
	aw = 2147483647
	goto Z
ac:
	bq = -1
	goto ad
v:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ck
	dU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dU
	Fn9292(m, b+736, b+464, b+448, b+432)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dW
	goto ae
af:
	ay = 2147483647
	goto ag
ah:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	l = c + base.I32_trunc_sat_f64_u(e0)
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if cX != 0 {
		goto aB
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	r = cY
aC:
	aB = int32(uint32(l2)>>2) & 1
	if ap == 0 {
		goto x
	}
	if d != 0 {
		goto aD
	}
	v = float64(0)
aE:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto y
	}
	bB = base.I32_trunc_sat_f64_s(v)
aF:
	if r < 1 {
		goto x
	}
	bC = l + 12
	aE = c + 8
	ab = 0
	f = d
	H = float64(1)
	A = bB
aG:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if P != 0 {
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = c + c4 + ab*20
	bF = bD + 18
	bG = bD
aI:
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	c7 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(c7)
	if cr == 5 {
		p = f
		I = H
		Q = A
		goto e
	}
	if aB == 0 {
		goto aJ
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[76]))
	if P != 0 {
		goto aK
	}
	bH = bC
aL:
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if P != 0 {
		goto aM
	}
	bI = 20
aN:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c+c9+ab*bI+16))))
	if da&4 == 0 {
		p = f
		I = H
		Q = A
		goto e
	}
aJ:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ed
	B = Fn9209(m, b+304)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if B == -1 {
		p = f
		I = H
		Q = A
		goto e
	}
	if base.B2i32(e == 36)&base.B2i32(B < d) != 0 {
		p = f
		I = H
		Q = A
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a2 = base.F64_convert_i32_s(f)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a2
	bJ = f + 1
	if -1 < f {
		ac = f
		goto aO
	}
	if base.F64_gt(a2, float64(0)) != 0 {
		goto aP
	}
	bK = 0
aQ:
	ac = bK
aO:
	if bJ < f {
		goto aR
	}
	bL = bJ
aS:
	if B < A {
		goto aT
	}
	cC = H
aU:
	if 2147483646 < uint32(ac) {
		goto z
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(ac)) != 0 {
		goto z
	}
	cD = base.F64_convert_i32_s(B)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cD
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	ee = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ee
	Fn10112(m, j, ac, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cD
aV:
	p = bL
	I = cC
	Q = B
e:
	bM = ab + 1
	if r != bM {
		aE = aE + 12
		ab = bM
		f = p
		H = I
		A = Q
		goto aG
	}
	if base.F64_ne(I, float64(0)) != 0 {
		ad = p
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+j)+4))
	Fn8655(m, c+dd, p, 8, 4)
	a = m.M
	ad = p
A:
	if 1 <= ad {
		goto aW
	}
	ag = 0
aX:
	if ao == 0 {
		T = ag
		goto B
	}
	if r < 1 {
		T = ag
		goto B
	}
	bS = l + 12
	n = ag
	aI = c + 8
	ah = 0
aY:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if R != 0 {
		goto aZ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = c + dj + ah*20
	bV = bT + 18
	bW = bT
a0:
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cw
	dm = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dm)
	if cw == 5 {
		S = n
		goto m
	}
	if aB == 0 {
		goto a1
	}
	dn = *(*int32)(unsafe.Add(a, _consts[76]))
	if R != 0 {
		goto a2
	}
	bX = bS
a3:
	do = *(*int32)(unsafe.Add(a, uint32(bX)))
	if R != 0 {
		goto a4
	}
	bY = 20
a5:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+do+ah*bY+16))))
	if dp&4 == 0 {
		S = n
		goto m
	}
a1:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	dq = Fn9209(m, b+128)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != -1 {
		S = n
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a4 = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a4
	bZ = n + 1
	if -1 < n {
		ai = n
		goto a6
	}
	if base.F64_gt(a4, float64(0)) != 0 {
		goto a7
	}
	b0 = 0
a8:
	ai = b0
a6:
	if bZ < n {
		goto a9
	}
	b1 = bZ
ba:
	if 2147483646 < uint32(ai) {
		goto C
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(ai)) != 0 {
		goto C
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ez
	Fn10112(m, K, ai, b+64)
	a = m.M
	eA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eB
bb:
	S = b1
m:
	b2 = ah + 1
	if r != b2 {
		n = S
		aI = aI + 12
		ah = b2
		goto aY
	}
	T = S
B:
	if l2&2 == 0 {
		E = T
		goto d
	}
	if r < 1 {
		E = T
		goto d
	}
	g = T
	aJ = 0
	b3 = r
	aK = c
	aL = c + 18
bc:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if b4 != 0 {
		goto bd
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b6 = aL + b5
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	dt = *(*int32)(unsafe.Add(a, uint32(b6+-14)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dt)
	if cx != 5 {
		D = g
		goto f
	}
	b7 = c + b5 + aJ*20
be:
	b8 = 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+b8))))
	if b9&b8 != 0 {
		D = g
		goto f
	}
	if aB == 0 {
		goto bf
	}
	if b9&4 == 0 {
		D = g
		goto f
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a5 = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a5
	ca = g + 1
	if -1 < g {
		aj = g
		goto bg
	}
	if base.F64_gt(a5, float64(0)) != 0 {
		goto bh
	}
	cb = 0
bi:
	aj = cb
bg:
	if ca < g {
		goto bj
	}
	cc = ca
bk:
	if 2147483646 < uint32(aj) {
		goto D
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(aj)) != 0 {
		goto D
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = eL
	Fn10112(m, K, aj, b)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eN
bl:
	D = cc
f:
	cd = b3 + -1
	if cd != 0 {
		g = D
		aJ = aJ + 1
		b3 = cd
		aK = aK + 12
		aL = aL + 20
		goto bc
	}
	E = D
	goto d
k:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cl
	goto l
aj:
	if s&4398046511104 != 0 {
		bu = b + 736
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto l
aB:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	r = cZ
	goto aC
x:
	ad = d
	goto A
aD:
	bw = -1
	aC = d + bw
	a1 = base.F64_convert_i32_s(aC)
	if bw < aC {
		z = aC
		goto bm
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto bn
	}
	bx = 0
bo:
	z = bx
bm:
	if 2147483646 < uint32(z) {
		goto E
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(z)) != 0 {
		goto E
	}
	aD = c + j
	c0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(c0) <= uint32(z) {
		goto bp
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(z) < uint32(c1) {
		goto bq
	}
bp:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = co
g:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d4
br:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eb
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	v = e1
	goto aE
bn:
	bx = -1
	goto bo
E:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cq
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
	Fn9290(m, b+736, b+336, b+320)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d9
	goto br
bq:
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+c2+z<<3)))
	if t == 0 {
		cp = 0
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = cp
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = cp
		goto g
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = t
		goto g
	}
	if t&4398046511104 != 0 {
		by = b + 736
		*(*int64)(unsafe.Add(a, uint32(by)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
y:
	if base.F64_lt(v, float64(0)) != 0 {
		goto bs
	}
	bz = 2147483647
bt:
	if base.F64_ne(v, v) != 0 {
		goto bu
	}
	bA = bz
bv:
	bB = bA
	goto aF
bs:
	bz = -2147483648
	goto bt
bu:
	bA = 0
	goto bv
aH:
	c5 = *(*int32)(unsafe.Add(a, _consts[76]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+c5+P*24)+8))
	bE = aE + c6
	bF = bE + 9
	bG = bE
	goto aI
aK:
	bH = c + c8 + P*24 + 8
	goto aL
aM:
	bI = 12
	goto aN
aP:
	bK = -1
	goto aQ
aR:
	bL = 2147483647
	goto aS
aT:
	cC = float64(0)
	goto aU
z:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_s(B)
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cs
	ef = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ej = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ej
	Fn9292(m, b+736, b+288, b+272, b+256)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = el
	goto aV
aW:
	aF = c + j
	bN = 0
	C = bN
	aG = c
	ae = bN
bw:
	em = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	a3 = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a3
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(de) <= uint32(ae) {
		goto n
	}
	df = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(df) <= uint32(ae) {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	u = *(*int64)(unsafe.Add(a, uint32(aG+dg)))
	if u == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(u) {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
o:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	Fn9422(m, b+800, b+224, b+208)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if -1 < C {
		af = C
		goto by
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto bz
	}
	bP = 0
bA:
	af = bP
by:
	bQ = C + 1
	if 2147483646 < uint32(af) {
		goto F
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(af)) != 0 {
		goto F
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ep
	Fn10112(m, base.I32_trunc_sat_f64_u(e2), af, b+144)
	a = m.M
bB:
	if bQ < C {
		goto bC
	}
	aH = bQ
bD:
	bR = ae + 1
	if ad != bR {
		C = aH
		aG = aG + 8
		ae = bR
		goto bw
	}
	ag = aH
	goto aX
n:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	goto o
bx:
	if u&4398046511104 != 0 {
		bO = b + 736
		*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto o
bz:
	bP = -1
	goto bA
F:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ev
	Fn9292(m, b+736, b+192, b+176, b+160)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto bB
bC:
	aH = 2147483647
	goto bD
aZ:
	dk = *(*int32)(unsafe.Add(a, _consts[76]))
	dl = *(*int32)(unsafe.Add(a, uint32(c+dk+R*24)+8))
	bU = aI + dl
	bV = bU + 9
	bW = bU
	goto a0
a2:
	bX = c + dn + R*24 + 8
	goto a3
a4:
	bY = 12
	goto a5
a7:
	b0 = -1
	goto a8
a9:
	b1 = 2147483647
	goto ba
C:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	Fn9292(m, b+736, b+112, b+96, b+80)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eJ
	goto bb
bd:
	du = *(*int32)(unsafe.Add(a, _consts[76]))
	dv = *(*int32)(unsafe.Add(a, uint32(c+du+b4*24)+8))
	aM = aK + dv
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(aM+17))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cy
	dw = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dw)
	if cy != 5 {
		D = g
		goto f
	}
	b7 = aM
	goto be
bh:
	cb = -1
	goto bi
bj:
	cc = 2147483647
	goto bk
D:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	Fn9292(m, b+736, b+48, b+32, b+16)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eV
	goto bl
ak:
	F = E
	goto al
am:
	cf = aO
	goto an
}
