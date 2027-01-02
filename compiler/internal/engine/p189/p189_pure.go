package p189

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p188"
	"unsafe"
)

func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aW, b, aX, aY, J, d, l, aZ, n, u, a0, K, L, N, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, O, v, P, w, Q, e, R, a9, ba, S int32
	var bb, x, bc, bd, be, T, bf, bg, bh, o, bi, p, y, bj, U, V int32
	var W, bk, bl, bm, bn, bo, bp, bq, br, bs, X, q, bt, r, z, bu int32
	var Y, Z, aa, bv, bw, bx, by, bz, bA, ab, bB, A, B, ac, C, D int32
	var ad, f, ae, bC, bD, af, bE, bF, bG, bH, ag, ah, bI, bJ, bK, k int32
	var s, bL, t, E, bM, ai, aj, ak, bN, bO int32
	var c, bP, bQ, bR, bS, bT, bU, F, G, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, al, b3, b4, b5, b6, am, b7, b8, an, ao, H, ap, aq, ar, b9 int64
	var ca, cb, cc, cd, g, ce, cf, cg, ch, h, as, at, ci, cj, ck, cl int64
	var cm, au, av, cn, aw, co, ax, ay, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, az int64
	var aA, aB, aC, c2, c3, c4, c5, aD, aE, I, aF, aG, aH, c6, c7, c8 int64
	var c9, da, i, db, dc, j, aI, aJ, dd, de, df, dg, dh, aK, aL, aM int64
	var di, aN, dj, aO, aP, dk, dl, dm, aQ, aR, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, aS, aT, dw, dx, dy, dz, dA, dB, dC float64
	var aU, aV, dD float64
	aW = m.G0
	b = aW - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aX-(b+1088)) < 131073 {
		goto o
	}
	Fn8678(m, b+1088)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
o:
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
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bQ
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bR == 7 {
		goto u
	}
	l = J
v:
	if l == 0 {
		n = J
		goto w
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aZ
w:
	if n == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[2])))
	if int32(uint32(u)>>16) != n {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	K = d + a0
	L = u & 65535
	N = L << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bS
	dq = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dq
x:
	F = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = G
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b0
	Fn9876(m, b+800, b+704, b+688, b+672, b+656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b2
	Fn10157(m, b+1072, b+640, 694592, 6170496)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if al == 0 {
		goto b
	}
	if al != 7 {
		goto y
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(dr) == 0 {
		goto b
	}
y:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b4
	Fn10157(m, b+1056, b+624, 694592, 6170568)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b6
	Fn10157(m, b+1040, b+608, 899528, 6170640)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if am == 0 {
		goto b
	}
	if am != 7 {
		goto z
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(ds) == 0 {
		goto b
	}
z:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	Fn10157(m, b+800, b+592, 268120, 6170712)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	Fn10157(m, b+800, b+576, 319032, 6170784)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ap
	ar = H & 4294967295
	if ar == 72 {
		goto A
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ca
	Fn9115(m, b+1008, b+560)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	Fn10116(m, b+544)
	a = m.M
A:
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	O = base.I32_trunc_sat_f64_u(dt)
	v = d + O
	P = 0
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto B
	}
	w = P
C:
	Q = d + w
	e = P
D:
	if ar != 72 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if R <= e {
		goto c
	}
	if uint32(R) <= uint32(e) {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a9) <= uint32(e) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+ba+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = av
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cn
	if base.I32_wrap_i64(av) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(O)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	co = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = co
	Fn9424(m, b+960, b+480, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
G:
	o = e + 1
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ax
	if w != 0 {
		goto H
	}
	p = 0
I:
	if p == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+6177264+p<<2&28)))
	if int32(uint32(y)>>16) != p {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	U = d + bj
	V = y & 65535
	W = V << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cp
	dx = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dx
J:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	Fn10157(m, b+928, b+448, 694592, 6177336)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cx
	Fn10157(m, b+912, b+432, 899360, 6177408)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	Fn10157(m, b+896, b+416, 694592, 6177480)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	Fn10157(m, b+880, b+400, 899528, 6177552)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cD
	Fn10157(m, b+864, b+384, 262976, 6177624)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cF
	Fn10157(m, b+848, b+368, 694592, 6177696)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	Fn10157(m, b+832, b+352, 128032, 6177768)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	Fn160(m, b+800, l1, b+336, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		e = o
		goto D
	}
a:
	return
u:
	l = base.I32_trunc_sat_f64_u(dp)
	goto v
p:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	Fn9162(m, b+800, b+720, 872176, 6170424)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto x
b:
	X = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto K
	}
	q = X
L:
	if q == 0 {
		r = X
		goto M
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = bt
M:
	if r == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[3])))
	if int32(uint32(z)>>16) != r {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	Y = d + bu
	Z = z & 65535
	aa = Z << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cV
	dz = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dz
N:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c1
	Fn10157(m, b+800, b+224, 268120, 6177912)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn10157(m, b+800, b+208, 111736, 6177984)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aC
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	Fn9887(m, b+800, b+192, b+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c5
	Fn10157(m, b+800, b+160, 268120, 6178056)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	Fn10157(m, b+800, b+144, 663576, 6178128)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aF
	ab = 0
	aH = I & 4294967295
	if aH == 72 {
		A = ab
		goto O
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	Fn9115(m, b+1024, b+128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	Fn10116(m, b+112)
	a = m.M
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	A = base.I32_trunc_sat_f64_u(dA)
O:
	B = d + A
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ac = base.I32_trunc_sat_f64_u(dB)
	C = d + ac
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if da == 7 {
		goto P
	}
	D = 0
Q:
	ad = d + D
	f = ab
R:
	if aH != 72 {
		goto S
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if ae <= f {
		goto g
	}
	if uint32(ae) <= uint32(f) {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bC) <= uint32(f) {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bD+f<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
i:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aM
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = di
	if base.I32_wrap_i64(aM) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ac)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	dj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	Fn9424(m, b+976, b+48, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
U:
	k = b + 976
	s = f + 1
j:
	aO = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aO
	if D != 0 {
		goto V
	}
	t = 0
W:
	if t == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+6178200+t<<2&28)))
	if int32(uint32(E)>>16) != t {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ai = d + bM
	aj = E & 65535
	ak = aj << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	dD = *(*float64)(unsafe.Add(a, uint32(ai+ak+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dD
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	dn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = do
	Fn9887(m, b+800, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = s
	goto R
B:
	w = base.I32_trunc_sat_f64_u(du)
	goto C
d:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = au
	goto e
c:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if ck != 0 {
		goto X
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(dw) == 0 {
		goto b
	}
X:
	Fn10117(m)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cm
	Fn9116(m, b+800, b+496)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
E:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	Fn9207(m, b+800, b+528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ch
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	x = d + base.I32_trunc_sat_f64_u(dv)
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bc) < 3 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bd) <= 2 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+be)+16))
	if h == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(h) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
l:
	at = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(at+-1) {
		goto Z
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		o = e
		goto f
	}
	goto c
F:
	if g&4398046511104 != 0 {
		S = b + 800
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
k:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = as
	goto l
Y:
	if h&4398046511104 != 0 {
		T = b + 768
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto l
Z:
	if at == 0 {
		o = e
		goto f
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cj
	bf = Fn10003(m, b+512)
	a = m.M
	if bf == 0 {
		o = e
		goto f
	}
	goto c
H:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	p = bi
	goto I
q:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cr
	Fn9162(m, b+800, b+464, 624552, 6177264)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto J
K:
	q = base.I32_trunc_sat_f64_u(dy)
	goto L
r:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cX
	Fn9162(m, b+800, b+240, 455248, 6177840)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto N
P:
	D = base.I32_trunc_sat_f64_u(dC)
	goto Q
h:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aL
	goto i
g:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if df != 0 {
		goto aa
	}
	if A == 0 {
		goto ab
	}
aa:
	Fn10117(m)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	Fn9116(m, b+800, b+64)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
ab:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 3136
	return
S:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	Fn9207(m, b+816, b+96)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bF) < 3 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bG) <= 2 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bH)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
n:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(aJ+-1) {
		goto ad
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		k = b + 816
		s = f
		goto j
	}
	goto g
T:
	if i&4398046511104 != 0 {
		af = b + 800
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
m:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aI
	goto n
ac:
	if j&4398046511104 != 0 {
		ag = b + 736
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
ad:
	ah = b + 816
	if aJ == 0 {
		k = ah
		s = f
		goto j
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	bI = Fn10003(m, b+80)
	a = m.M
	if bI == 0 {
		k = ah
		s = f
		goto j
	}
	goto g
V:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	t = bL
	goto W
s:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	Fn9162(m, b+800, b+32, 455248, 6178200)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn1613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a8, b, a9, ba, N, c, f, bb, g, A, bc, O, P, Q, bd, be int32
	var R, h, bf, i, B, bg, S, T, U, bh, bi, V, j, bj, k, C int32
	var bk, W, X, Y, bl, bm, e, bn, bo, bp, Z, l, bq, n, D, br int32
	var aa, ab, ac, bs, bt, ad, bu, bv, ae, o, bw, p, E, bx, af, ag int32
	var ah, by, bz, ai, q, bA, r, F, bB, aj, ak, al, bC, bD, bE, am int32
	var s, bF, t, G, bG, an, ao, ap, bH, aq, bI, ar, bJ, bK, as, u int32
	var bL, v, H, bM, at, au, av, bN, aw, w, bO, x, I, bP, ax, ay int32
	var az, bQ, bR, bS, bT, bU, bV, aA, y, bW, z, J, bX, aB, aC, aD int32
	var bY, bZ, b0 int32
	var d, K, b1, b2, b3, b4, aE, aF, b5, b6, b7, b8, b9, ca, aG, aH int64
	var cb, cc, cd, ce, cf, cg, aI, aJ, aK, ch, ci, aL, cj, ck, L, cl int64
	var aM, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, aN, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aO, aP, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, aQ, aR, aS, aT, cV, cW, aU, cX, cY int64
	var cZ, c0, c1, c2, c3, aV, aW, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, aX, aY, aZ, a0, dP, dQ, dR, dS int64
	var dT, dU, dV, dW, dX, dY, a1, a2, a3, a4, a5, dZ, d0, d1, d2, d3 float64
	var d4, d5, a6, a7, d6, d7, d8, d9, ea, eb, ec, ed, ee float64
	a8 = m.G0
	b = a8 - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a9-(b+1024)) < 131073 {
		goto h
	}
	Fn8678(m, b+1024)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == K {
		goto v
	}
	f = N
w:
	if f == 0 {
		g = N
		goto x
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bb
x:
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(A)>>16) != g {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	O = c + bc
	P = A & 65535
	Q = P << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b2
	dU = *(*float64)(unsafe.Add(a, uint32(O+Q+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dU
y:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b6
	Fn9881(m, b+960, b+720, b+704)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	R = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto z
	}
	h = R
A:
	if h == 0 {
		i = R
		goto B
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bf
B:
	if i == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[5])))
	if int32(uint32(B)>>16) != i {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	S = c + bg
	T = B & 65535
	U = T << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b8
	dW = *(*float64)(unsafe.Add(a, uint32(S+U+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dW
C:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aG
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cc
	Fn9881(m, b+928, b+672, b+656)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	V = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto D
	}
	j = V
E:
	if j == 0 {
		k = V
		goto F
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bj
F:
	if k == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[6])))
	if int32(uint32(C)>>16) != k {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	W = c + bk
	X = C & 65535
	Y = X << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ce
	dY = *(*float64)(unsafe.Add(a, uint32(W+Y+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dY
G:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aI
	Fn10157(m, b+896, b+624, 97528, 3163992)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if aK != 1 {
		goto H
	}
	e = base.F64_eq(a1, float64(78))
l:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(e)
	Fn10157(m, b+944, b+608, 97528, 3164064)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if aL != 1 {
		goto I
	}
	if base.F64_ne(a2, float64(14)) != 0 {
		goto c
	}
d:
	if e == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aM+-1) {
		goto J
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) != 1 {
		goto f
	}
e:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cG
	ae = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cH == 7 {
		goto K
	}
	o = ae
L:
	if o == 0 {
		p = ae
		goto M
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bw
M:
	if p == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[7])))
	if int32(uint32(E)>>16) != p {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	af = c + bx
	ag = E & 65535
	ah = ag << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	d3 = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d3
N:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cL
	Fn9870(m, b+1008, b+432, b+416, b+400)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cQ
	ai = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto O
	}
	q = ai
P:
	if q == 0 {
		r = ai
		goto Q
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bA
Q:
	if r == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[8])))
	if int32(uint32(F)>>16) != r {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aj = c + bB
	ak = F & 65535
	al = ak << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cS
	d5 = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d5
R:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	aT = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cV
	Fn9870(m, b+784, b+368, b+352, b+336)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(aU+-1) {
		goto S
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto o
	}
b:
	as = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto T
	}
	u = as
U:
	if u == 0 {
		v = as
		goto V
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bL
V:
	if v == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[9])))
	if int32(uint32(H)>>16) != v {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	at = c + bM
	au = H & 65535
	av = au << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = de
	ea = *(*float64)(unsafe.Add(a, uint32(at+av+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ea
W:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = di
X:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ds
	Fn9881(m, b+976, b+192, b+176)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if bS == 0 {
		goto Y
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dw
	Fn9166(m, b+800, b+160, 368, b+144, 3164784, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	Fn9166(m, b+800, b+128, 128088, b+112, 3164856, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	Fn9166(m, b+800, b+96, 127912, b+80, 3164928, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dK
	aA = 0
	ed = *(*float64)(unsafe.Add(a, uint32(l2)))
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dL == 7 {
		goto Z
	}
	y = aA
aa:
	if y == 0 {
		z = aA
		goto ab
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bW
ab:
	if z == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[10])))
	if int32(uint32(J)>>16) != z {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aB = c + bX
	aC = J & 65535
	aD = aC << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dM
	ee = *(*float64)(unsafe.Add(a, uint32(aB+aD+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ee
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	a0 = 4681799675907407872
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	dR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dP
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bZ = m.ExcPending
	if bZ == 0 {
		m.G0 = b + 3072
		return
	}
a:
	return
v:
	f = base.I32_trunc_sat_f64_u(dT)
	goto w
i:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	Fn9162(m, b+800, b+736, 244960, 3163776)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto y
z:
	h = base.I32_trunc_sat_f64_u(dV)
	goto A
j:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	Fn9162(m, b+800, b+688, 264728, 3163848)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto C
D:
	j = base.I32_trunc_sat_f64_u(dX)
	goto E
k:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cg
	Fn9162(m, b+800, b+640, 245536, 3163920)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto G
H:
	if base.I32_wrap_i64(aK) != 1 {
		e = 0
		goto l
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(a1) == 78)
	goto l
g:
	aw = 0
	eb = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto ac
	}
	w = aw
ad:
	if w == 0 {
		x = aw
		goto ae
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bO
ae:
	if x == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[11])))
	if int32(uint32(I)>>16) != x {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ax = c + bP
	ay = I & 65535
	az = ay << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	ec = *(*float64)(unsafe.Add(a, uint32(ax+az+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ec
af:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = do
	goto X
c:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ck
	Fn10157(m, b+800, b+592, 97528, 3164136)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	cl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cl
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if L != 1 {
		goto ag
	}
	if base.F64_eq(a3, float64(17)) != 0 {
		goto d
	}
	goto g
I:
	if base.I32_wrap_i64(aL) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(a2) == 14 {
		goto d
	}
	goto c
ag:
	if base.I32_wrap_i64(L) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(a3) != 17 {
		goto g
	}
	goto d
f:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cp
	Z = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto ah
	}
	l = Z
ai:
	if l == 0 {
		n = Z
		goto aj
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bq
aj:
	if n == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[12])))
	if int32(uint32(D)>>16) != n {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aa = c + br
	ab = D & 65535
	ac = ab << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	d0 = *(*float64)(unsafe.Add(a, uint32(aa+ac+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d0
ak:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cv
	bt = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ad = c + bt
	d1 = *(*float64)(unsafe.Add(a, uint32(ad)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = d1
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aN
	cw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cw
	Fn10157(m, b+848, b+528, 275872, 3164280)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cz
	Fn9876(m, b+800, b+512, b+496, b+480, b+464)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
J:
	if aM == 0 {
		goto f
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cn
	bp = Fn10003(m, b+560)
	a = m.M
	if bp != 0 {
		goto e
	}
	goto f
ah:
	l = base.I32_trunc_sat_f64_u(dZ)
	goto ai
t:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ct
	Fn9162(m, b+800, b+544, 245448, 3164208)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto ak
K:
	o = base.I32_trunc_sat_f64_u(d2)
	goto L
m:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cK
	Fn9162(m, b+800, b+448, 269720, 3164352)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto N
O:
	q = base.I32_trunc_sat_f64_u(d4)
	goto P
n:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cU
	Fn9162(m, b+800, b+384, 264544, 3164424)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto R
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4607182418800017408
	if e == 0 {
		goto b
	}
	am = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto al
	}
	s = am
am:
	if s == 0 {
		t = am
		goto an
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bF
an:
	if t == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[13])))
	if int32(uint32(G)>>16) != t {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	an = c + bG
	ao = G & 65535
	ap = ao << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	aq = an + ap + G&65528 + 8
	aV = c0
ao:
	d7 = *(*float64)(unsafe.Add(a, uint32(aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	bI = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ar = c + bI
	d8 = *(*float64)(unsafe.Add(a, uint32(ar)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = d7
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	Fn10157(m, b+816, b+288, 275840, 3164568)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c7
	Fn9876(m, b+800, b+272, b+256, b+240, b+224)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
S:
	if aU == 0 {
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	bE = Fn10003(m, b+320)
	a = m.M
	if bE == 0 {
		goto b
	}
	goto o
al:
	s = base.I32_trunc_sat_f64_u(d6)
	goto am
u:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	Fn9162(m, b+800, b+304, 245448, 3164496)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	aq = b + 800
	aV = c3
	goto ao
T:
	u = base.I32_trunc_sat_f64_u(d9)
	goto U
p:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	Fn9162(m, b+800, b+208, 277016, 3164640)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto W
ac:
	w = base.I32_trunc_sat_f64_u(eb)
	goto ad
s:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dm
	Fn9162(m, b+800, b+576, 277048, 3164712)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto af
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	y = base.I32_trunc_sat_f64_u(ed)
	goto aa
q:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	Fn9162(m, b+800, b+64, 245008, 3165000)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, bj, bk, bl, c, l, e, ad, n, bm, o, N, bn, ae, af int32
	var ag, bo, bp, ah, p, bq, q, O, br, ai, aj, ak, bs, bt, al, r int32
	var bu, s, P, bv, am, an, ao, bw, bx, ap, t, by, u, Q, bz, aq int32
	var ar, as, bA, bB, at, v, bC, w, R, bD, au, av, aw, bE, bF, bG int32
	var ax, bH, bI, ay, az, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, aA int32
	var x, bT, y, S, bU, aB, aC, aD, bV, bW, bX, bY, aE, aF, T, z int32
	var bZ, b0, b1, b2, f, aG, b3, A, b4, b5, aH, aI, U, B, b6, b7 int32
	var b8, b9, g, aJ, ca, C, V, aK, cb, D, E, cc, cd, ce, aL, aM int32
	var W, F, cf, cg, ch, ci, h, aN, cj, G, ck, i, cl, cm, cn, co int32
	var d, aO, cp, cq, cr, cs, X, ct, cu, cv, cw, cx, cy, cz, Y, cA int64
	var cB, cC, cD, cE, cF, cG, Z, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, aP, aQ, H, cV, cW, aR, cX, I, aS, aT, cY int64
	var cZ, c0, c1, c2, c3, aU, aV, c4, aa, ab, J, c5, c6, aW, c7, c8 int64
	var K, c9, L, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, aX, dq, dr, ds, dt, du, dv, dw, aY, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, ac, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, aZ, dR, dS, dT, dU, dV, dW, dX, a0, j, a1, a2, a3, a4, dY int64
	var dZ, a5, k, a6, a7, a8, a9, d0, d1 int64
	var d2, d3, d4, ba, bb, d5, d6, bc, bd, d7, d8, be, bf, d9, ea, eb float64
	var ec, ed, ee, bg, bh, ef, eg, eh, ei float64
	bi = m.G0
	b = bi - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bj-(b+1360)) < 131073 {
		goto e
	}
	Fn8678(m, b+1360)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	bl = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, l1, 2)
	a = m.M
	e = c + l
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = d2
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aO)
	ad = base.I32_wrap_i64(aO)
	if uint32(ad) < 3 {
		goto r
	}
	Fn10056(m, l)
	a = m.M
r:
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto s
	}
	n = 0
t:
	if n == 0 {
		o = bl
		goto u
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bm
u:
	if o == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[14])))
	if int32(uint32(N)>>16) != o {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ae = c + bn
	af = N & 65535
	ag = af << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cq
	d4 = *(*float64)(unsafe.Add(a, uint32(ae+ag+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = d4
v:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = X
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ct
	if 1 < uint64(X+-1) {
		goto w
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto g
	}
h:
	a5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a5
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = k
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	a7 = 4692100450592227328
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = k
	a9 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	Fn9118(m, b+1168, b+64, b+48, b+32, b+16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	Fn10015(m, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	n = base.I32_trunc_sat_f64_u(d3)
	goto t
f:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cs
	Fn9162(m, b+3424, b+896, 486304, 4345440)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto v
g:
	ah = 0
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto x
	}
	p = ah
y:
	if p == 0 {
		q = ah
		goto z
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bq
z:
	if q == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[15])))
	if int32(uint32(O)>>16) != q {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ai = c + br
	aj = O & 65535
	ak = aj << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cx
	d6 = *(*float64)(unsafe.Add(a, uint32(ai+ak+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = d6
A:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cA
	if 1 < uint64(Y+-1) {
		goto B
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		goto c
	}
d:
	a0 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = j
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a1
	a2 = 4692103474249203712
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j
	a4 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	Fn9118(m, b+1088, b+800, b+784, b+768, b+752)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dZ
	Fn10015(m, b+736)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if X == 0 {
		goto h
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cv
	bp = Fn10003(m, b+880)
	a = m.M
	if bp == 0 {
		goto h
	}
	goto g
x:
	p = base.I32_trunc_sat_f64_u(d5)
	goto y
i:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cz
	Fn9162(m, b+3424, b+864, 486320, 4345512)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto A
c:
	al = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto C
	}
	r = al
D:
	if r == 0 {
		s = al
		goto E
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bu
E:
	if s == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[16])))
	if int32(uint32(P)>>16) != s {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	am = c + bv
	an = P & 65535
	ao = an << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cE
	d8 = *(*float64)(unsafe.Add(a, uint32(am+ao+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = d8
F:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Z
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cH
	if 1 < uint64(Z+-1) {
		goto G
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto d
	}
k:
	if ad == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 4607182418800017408
	ap = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto I
	}
	t = ap
J:
	if t == 0 {
		u = ap
		goto K
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = by
K:
	if u == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[17])))
	if int32(uint32(Q)>>16) != u {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aq = c + bz
	ar = Q & 65535
	as = ar << 3
	*(*int64)(unsafe.Add(a, uint32(aq+as+Q&65528)+8)) = 4607182418800017408
	bA = 2
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))) = uint8(bA)
L:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cQ
	at = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cR == 7 {
		goto M
	}
	v = at
N:
	if v == 0 {
		w = at
		goto O
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bC
O:
	if w == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[18])))
	if int32(uint32(R)>>16) != w {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	au = c + bD
	av = R & 65535
	aw = av << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cS
	eb = *(*float64)(unsafe.Add(a, uint32(au+aw+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = eb
P:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aQ
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = H
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	Fn9870(m, b+1312, b+672, b+656, b+640)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = c + bG
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+80)))
	ec = *(*float64)(unsafe.Add(a, uint32(ax)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aR
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cX
	Fn10157(m, b+1280, b+624, 484256, 4345800)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	aS = 4692104711199784960
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c2
	Fn9876(m, b+1296, b+608, b+592, b+576, b+560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ed
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto Q
	}
	Fn10056(m, l)
	a = m.M
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = c + ay
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(az)+80)))
	ee = *(*float64)(unsafe.Add(a, uint32(az)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c4
	Fn10157(m, b+3424, b+544, 484240, 4345872)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ab
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	Fn9870(m, b+960, b+528, b+512, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aW+-1) {
		goto R
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto n
	}
o:
	aA = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto S
	}
	x = aA
T:
	if x == 0 {
		y = aA
		goto U
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = bT
U:
	if y == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[19])))
	if int32(uint32(S)>>16) != y {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aB = c + bU
	aC = S & 65535
	aD = aC << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dn
	eh = *(*float64)(unsafe.Add(a, uint32(aB+aD+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = eh
V:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aX
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dq
	if base.I32_wrap_i64(aX) != 72 {
		goto W
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ei))+12))
	if bW == 0 {
		goto X
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ds
	Fn10157(m, b+1248, b+240, 111680, 4346160)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 2
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[21]))))
	T = aE * 12
	z = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22])))
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	if uint32(bZ) <= uint32(z) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))) = z + aF
	b0 = *(*int32)(unsafe.Add(a, _consts[24]))
	b1 = 72
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(z)>>4)))) = uint8(b1)
	f = z
Z:
	aG = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = b3 + f
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = du
	Fn10109(m, f, 0, b+224)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dw
	Fn10109(m, f, 1, b+208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(f)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	Fn9870(m, b+3424, b+192, b+176, b+160)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	i = b + 1312
b:
	dW = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dX
	m.G0 = b + 3440
	return
B:
	if Y == 0 {
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	bt = Fn10003(m, b+848)
	a = m.M
	if bt != 0 {
		goto d
	}
	goto c
C:
	r = base.I32_trunc_sat_f64_u(d7)
	goto D
j:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cG
	Fn9162(m, b+3424, b+832, 486336, 4345584)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto F
G:
	if Z == 0 {
		goto k
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cJ
	bx = Fn10003(m, b+816)
	a = m.M
	if bx != 0 {
		goto d
	}
	goto k
q:
	Fn10017(m, 42, 97192)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	t = base.I32_trunc_sat_f64_u(d9)
	goto J
l:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cO
	Fn9166(m, b+3424, b+720, 486368, b+704, 4345656, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto L
M:
	v = base.I32_trunc_sat_f64_u(ea)
	goto N
m:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	Fn9162(m, b+3424, b+688, 486400, 4345728)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto P
n:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = K
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c9
	if K == 0 {
		goto q
	}
	if K != 7 {
		goto aa
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.I32_trunc_sat_f64_u(ef) == 0 {
		goto q
	}
aa:
	bM = *(*int32)(unsafe.Add(a, _consts[25]))
	bN = Fn10113(m, bM+4168, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bN)
	if base.I32_wrap_i64(K) != 32 {
		goto ab
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = L
	da = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	Fn8768(m, b+1216, b+400, b+384, b+368)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	i = b + 1216
	goto b
R:
	if aW == 0 {
		goto o
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c8
	bL = Fn10003(m, b+480)
	a = m.M
	if bL == 0 {
		goto o
	}
	goto n
ab:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = df
	Fn10157(m, b+1200, b+464, 54560, 6244800)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dl
	Fn9870(m, b+1216, b+448, b+432, b+416)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	i = b + 1216
	goto b
S:
	x = base.I32_trunc_sat_f64_u(eg)
	goto T
p:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dp
	Fn9162(m, b+3424, b+352, 486384, 4346088)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto V
W:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dM
	Fn10157(m, b+1200, b+336, 111680, 6244872)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 2
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[21]))))
	W = aL * 12
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	cf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[23])))
	if uint32(cf) <= uint32(F) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22]))) = F + aM
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
	ch = 72
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(F)>>4)))) = uint8(ch)
	h = F
ad:
	aN = 0
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	G = cj + h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dO
	Fn10109(m, h, 0, b+320)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dQ
	Fn10109(m, h, 1, b+304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(h)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dV
	Fn9870(m, b+1328, b+288, b+272, b+256)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	i = b + 1312
	goto b
X:
	b5 = 2
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[21]))))
	U = aH * 12
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22])))
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	if uint32(b6) <= uint32(B) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22]))) = B + aI
	b7 = *(*int32)(unsafe.Add(a, _consts[24]))
	b8 = 72
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(B)>>4)))) = uint8(b8)
	g = B
af:
	aJ = 0
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ca + g
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	V = 0
	Fn10109(m, g, V, b+144)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	aK = 1
	Fn10109(m, g, aK, b+128)
	a = m.M
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(g)
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	D = Fn10049(m, cb, 72)
	a = m.M
	E = c + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	Fn10109(m, D, V, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	Fn9301(m, b+3424, b+96, b+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	i = b + 1312
	goto b
Y:
	b2 = Fn10019(m, aF, 72)
	a = m.M
	f = b2
	goto Z
ae:
	b9 = Fn10019(m, aI, 72)
	a = m.M
	g = b9
	goto af
ac:
	ci = Fn10019(m, aM, 72)
	a = m.M
	h = ci
	goto ad
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, aU, aV, d, i, c, aW, aX, aY, j, k, aZ int32
	var a0, a1, a2, l, a3, a4, a5, a6, a7, n, a8, a9, ba, bb, bc, o int32
	var bd, be, bf, bg, p, q, bh, bi, bj, bk, bl, r, h, bm, bn, bo int32
	var bp, bq, br, s, bs, bt, bu, t, bv, bw, bx, by, bz, u, bA, bB int32
	var bC, v, bD, bE, bF, w, bG, bH, bI, x, bJ, bK, bL, y, bM, bN int32
	var bO, z, bP, bQ, bR, bS, A, bT, bU, bV, bW int32
	var e, B, bX, bY, C, D, bZ, b0, b1, b2, E, b3, b4, F, G, b5 int64
	var b6, H, I, b7, b8, J, K, b9, ca, L, N, cb, cc, O, P, cd int64
	var ce, Q, R, cf, cg, S, T, ch, ci, U, V, cj, ck, W, X, cl int64
	var cm, Y, Z, cn, co, aa, ab, cp, cq, ac, ad, cr, cs, ae, af, ct int64
	var cu, ag, ah, cv, cw, ai, aj, cx, cy, ak, al, cz, cA, am, an, cB int64
	var cC, ao, ap, cD, cE, aq, ar, cF, cG, as, at, cH, cI, au, av, cJ int64
	var cK, aw, ax, cL, cM, ay, az, cN, cO, aA, aB, cP, cQ, aC, aD, cR int64
	var cS, aE, aF, cT, cU, aG, cV, cW, cX, cY, aH, cZ, c0, aI, aJ, aK int64
	var c1, f, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var aL, aM, dg, dh int64
	var aN, aO, di, dj, g, aP, dk float64
	aQ = m.G0
	b = aQ - 3760
	m.G0 = b
	if 33030144 <= uint32(b+1712) {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aR-(b+1712)) < 131073 {
		goto f
	}
	Fn8678(m, b+1712)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(B+-1) {
		goto g
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto e
	}
h:
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b2
	Fn10157(m, b+1696, b+1104, 97528, 2631408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if d|128 != 195 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	c = i + base.I32_trunc_sat_f64_u(di)
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aW + -9 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 13:
		goto s
	case 15:
		goto t
	case 16:
		goto u
	case 18:
		goto v
	}
a:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW == 0 {
		goto w
	}
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	Fn10004(m, l0, b+48, b+32)
	a = m.M
d:
	m.G0 = b + 3760
	return
c:
	return
e:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aU == 0 {
		goto x
	}
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto d
g:
	if B == 0 {
		goto e
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bY
	aT = Fn10003(m, b+1120)
	a = m.M
	if aT != 0 {
		goto h
	}
	goto e
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(aJ == 0) == 0 {
		goto y
	}
	g = float64(1)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = g
	aP = float64(0)
	if base.F64_gt(g, aP)|base.F64_lt(g, aP) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	A = i + l1
	dk = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = dk
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c1
	Fn10157(m, b+1648, b+160, 6328, 2631552)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
	Fn9876(m, b+1152, b+144, b+128, b+112, b+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c9
A:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bV == 0 {
		goto B
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto d
C:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aH
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c0
	aI = 4681586370651619328
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	bS = Fn10130(m, b+224, b+208)
	a = m.M
	if bS == 0 {
		goto a
	}
	goto b
k:
	if d != 195 {
		goto D
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = bN
E:
	if z != 80 {
		goto a
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aF
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cU
	aG = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aF
	bP = Fn10130(m, b+1088, b+1072)
	a = m.M
	if bP == 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cW
	Fn10157(m, b+1680, b+1056, 98312, 2631480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cY
	bR = Fn10129(m, b+1040, 100312, 11)
	a = m.M
	if bR != 0 {
		goto b
	}
	goto a
u:
	if d != 195 {
		goto F
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	y = bK
G:
	if y != 84 {
		goto a
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aD
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cS
	aE = 4681627602337660928
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	bM = Fn10130(m, b+1024, b+1008)
	a = m.M
	if bM == 0 {
		goto a
	}
	goto b
i:
	if d != 195 {
		goto H
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = bH
I:
	if x != 84 {
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aB
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cQ
	aC = 4681626502826033152
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	bJ = Fn10130(m, b+992, b+976)
	a = m.M
	if bJ == 0 {
		goto a
	}
	goto b
j:
	if d != 195 {
		goto J
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = bE
K:
	if w != 79 {
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = az
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cO
	aA = 4681625403314405376
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = az
	bG = Fn10130(m, b+960, b+944)
	a = m.M
	if bG == 0 {
		goto a
	}
	goto b
v:
	if d != 195 {
		goto L
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	v = bB
M:
	if v != 68 {
		goto a
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ax
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cM
	ay = 4681623204291149824
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ax
	bD = Fn10130(m, b+928, b+912)
	a = m.M
	if bD == 0 {
		goto a
	}
	goto b
m:
	if d != 195 {
		goto N
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = by
O:
	if u != 68 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = av
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cK
	aw = 4681621555023708160
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	bA = Fn10130(m, b+896, b+880)
	a = m.M
	if bA == 0 {
		goto a
	}
	goto b
n:
	if d != 195 {
		goto P
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = bt
Q:
	switch t&65535 + -68 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		goto a
	}
l:
	if d != 195 {
		goto T
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = bq
U:
	if s != 68 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = an
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cC
	ao = 4681615507709755392
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	bs = Fn10130(m, b+768, b+752)
	a = m.M
	if bs == 0 {
		goto a
	}
	goto b
p:
	if d != 195 {
		goto V
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	r = bk
W:
	h = r & 65535
	if h == 68 {
		goto X
	}
	if h == 84 {
		goto Y
	}
	if h != 73 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cu
	ag = 4681608910639988736
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	bm = Fn10130(m, b+640, b+624)
	a = m.M
	if bm == 0 {
		goto a
	}
	goto b
s:
	if d != 195 {
		goto Z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = bf
aa:
	q = p & 65535
	if q == 84 {
		goto ab
	}
	if q != 69 {
		goto a
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Z
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = co
	aa = 4681602313570222080
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Z
	bh = Fn10130(m, b+544, b+528)
	a = m.M
	if bh == 0 {
		goto a
	}
	goto b
t:
	if d != 195 {
		goto ac
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = bb
ad:
	switch o&65535 + -68 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		goto a
	}
r:
	if d != 195 {
		goto ag
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = a6
ah:
	switch n&65535 + -68 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		goto a
	case 5:
		goto ak
	}
o:
	if d != 195 {
		goto al
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = a1
am:
	switch l&65535 + -67 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		goto a
	}
q:
	if d != 195 {
		goto ap
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = aX
aq:
	k = j & 65535
	switch k + -84 {
	case 0:
		goto ar
	case 1:
		goto a
	case 2:
		goto C
	default:
	}
	if k != 70 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = E
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	F = 4681507205814419456
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aZ = Fn10130(m, b+192, b+176)
	a = m.M
	if aZ == 0 {
		goto a
	}
	goto b
ap:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = aY
	goto aq
ar:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = G
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	H = 4681588019919060992
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	a0 = Fn10130(m, b+256, b+240)
	a = m.M
	if a0 == 0 {
		goto a
	}
	goto b
al:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = a2
	goto am
ao:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = K
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ca
	L = 4681589669186502656
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	a4 = Fn10130(m, b+352, b+336)
	a = m.M
	if a4 != 0 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = N
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	O = 4681591318453944320
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	a5 = Fn10130(m, b+320, b+304)
	a = m.M
	if a5 == 0 {
		goto a
	}
	goto b
an:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = I
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	J = 4681539091651624960
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	a3 = Fn10130(m, b+288, b+272)
	a = m.M
	if a3 == 0 {
		goto a
	}
	goto b
ag:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = a7
	goto ah
ak:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = T
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ci
	U = 4681596266256269312
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	ba = Fn10130(m, b+448, b+432)
	a = m.M
	if ba == 0 {
		goto a
	}
	goto b
ai:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = R
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cg
	S = 4681594616988827648
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	a9 = Fn10130(m, b+416, b+400)
	a = m.M
	if a9 == 0 {
		goto a
	}
	goto b
aj:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = P
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	Q = 4681592967721385984
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	a8 = Fn10130(m, b+384, b+368)
	a = m.M
	if a8 == 0 {
		goto a
	}
	goto b
ac:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = bc
	goto ad
ae:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = X
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	Y = 4681600114546966528
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	be = Fn10130(m, b+512, b+496)
	a = m.M
	if be == 0 {
		goto a
	}
	goto b
af:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = V
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	W = 4681597915523710976
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	bd = Fn10130(m, b+480, b+464)
	a = m.M
	if bd == 0 {
		goto a
	}
	goto b
Z:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = bg
	goto aa
ab:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ab
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cq
	ac = 4681604512593477632
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	bi = Fn10130(m, b+608, b+592)
	a = m.M
	if bi != 0 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ad
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cs
	ae = 4681606711616733184
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	bj = Fn10130(m, b+576, b+560)
	a = m.M
	if bj == 0 {
		goto a
	}
	goto b
V:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	r = bl
	goto W
Y:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aj
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cy
	ak = 4681612209174872064
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aj
	bo = Fn10130(m, b+736, b+720)
	a = m.M
	if bo != 0 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = al
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cA
	am = 4681613858442313728
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	bp = Fn10130(m, b+704, b+688)
	a = m.M
	if bp == 0 {
		goto a
	}
	goto b
X:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ah
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cw
	ai = 4681610559907430400
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	bn = Fn10130(m, b+672, b+656)
	a = m.M
	if bn == 0 {
		goto a
	}
	goto b
T:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	s = br
	goto U
P:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = bu
	goto Q
S:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = at
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cI
	au = 4681619905756266496
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = at
	bx = Fn10130(m, b+864, b+848)
	a = m.M
	if bx == 0 {
		goto a
	}
	goto b
R:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ap
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cE
	aq = 4681616607221383168
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	bv = Fn10130(m, b+832, b+816)
	a = m.M
	if bv != 0 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ar
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	as = 4681618256488824832
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	bw = Fn10130(m, b+800, b+784)
	a = m.M
	if bw == 0 {
		goto a
	}
	goto b
N:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	u = bz
	goto O
L:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	v = bC
	goto M
J:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	w = bF
	goto K
H:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = bI
	goto I
F:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	y = bL
	goto G
D:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	z = bO
	goto E
y:
	dj = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(aJ == 7) & base.B2i32(base.I32_trunc_sat_f64_u(dj) == 0))
	goto z
B:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto d
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, an, d, g, ao, x, ap, aq, ar, as, at int32
	var au, y, av, aw, ax, ay, z, e, az, aA, A, aB, aC, aD, aE, aF int32
	var aG, h, i, B, aH, aI, aJ, aK, C, aL, aM, aN, aO, aP, aQ, D int32
	var aR, aS, aT, aU, E, f, aV, aW, F, aX, aY, aZ, a0, a1, a2, j int32
	var k, G, a3, a4, a5, a6, H, a7, a8, a9, ba int32
	var c, bb, bc, bd, be, bf, bg, bh, I, bi, bj, bk, bl, bm, bn, bo int64
	var J, bp, bq, br, bs, K, L, bt, bu, N, bv, l, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, O, bG, bH, bI, n, q, bJ, P, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, Q, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, R, ca, cb, cc, cd, ce, S int64
	var cf, cg, ch, ci, cj, T, ck, U, V, cl, cm, cn, co, W, cp, o int64
	var cq, cr, cs, ct, cu, cv, cw, cx, X, Y, Z, cy, cz, cA, p, r int64
	var aa, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, ab, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, ac, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, ad, db, ae, af, dc, dd, de, df int64
	var dg, dh, s, ag, ah, di, dj, dk, t, u, dl, dm, dn, do, dp, dq float64
	var dr, v, w, ds, dt, du float64
	ai = m.G0
	b = ai - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+1520)) < 131073 {
		goto b
	}
	Fn8678(m, b+1520)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bc
	Fn10157(m, b+1504, b+912, 97528, 5319960)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = be
	am = Fn10129(m, b+896, 102696, 19)
	a = m.M
	if am == 0 {
		goto k
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bg
	Fn10157(m, b+1216, b+880, 133880, 5320032)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	*(*float64)(unsafe.Add(a, uint32(l0))) = dg
c:
	m.G0 = b + 3568
	return
a:
	return
k:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	g = d + l1
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	x = d + ao
	dh = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = dh
	I = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	Fn10157(m, b+1472, b+864, 111328, 5320104)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bo
	Fn9870(m, b+1200, b+848, b+832, b+816)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = base.F64_convert_i32_u(l1)
	J = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(J+-1) {
		goto l
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto d
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	dp = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dp
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	Fn10157(m, b+1408, b+352, 262976, 5320752)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = o
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cq
	if o == 0 {
		goto m
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	D = base.I32_trunc_sat_f64_u(dq)
	if o != 7 {
		goto f
	}
	if D != 0 {
		goto f
	}
m:
	Fn10017(m, 42, 97192)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bs
	Fn10157(m, b+1440, b+784, 143416, 5320176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bu
	Fn9878(m, b+1456, b+768, b+752)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	di = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = di
	N = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	Fn10157(m, b+1408, b+736, 262976, 5320248)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = l
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bw
	if l == 0 {
		goto g
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	y = base.I32_trunc_sat_f64_u(dj)
	if l != 7 {
		goto n
	}
	if y == 0 {
		goto g
	}
n:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = by
	Fn10157(m, b+1376, b+720, 111736, 5320320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	Fn10157(m, b+1360, b+704, 368, 5320392)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if bB&4294967167 != 67 {
		goto o
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bD
p:
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 4687006138342834176
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4694247315764936704
	Fn10143(m, b+1344, 3, b+1136)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bI
	Fn10157(m, b+1216, b+672, 128032, 5320464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if n == 0 {
		goto q
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if n != 7 {
		u = t
		q = n
		goto h
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		u = t
		q = n
		goto h
	}
q:
	u = float64(0)
	q = 7
h:
	z = 4
	Fn9120(m, b+1312, z)
	a = m.M
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	e = d + base.I32_trunc_sat_f64_u(dl)
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dm
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bJ)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(az)
	aA = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if A != 0 {
		goto r
	}
	aB = Fn10115(m, 698624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aB)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bM
	Fn9394(m, b+1216, b+656, 2460048, b+640)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
s:
	if base.I32_wrap_i64(l) != 72 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+y)+12))
	if aD == 0 {
		goto u
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	Fn10157(m, b+1248, b+560, 111680, 5320536)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bU
	Fn9870(m, b+1280, b+544, b+528, b+512)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
v:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	C = d + aK
	R = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[27]))))
	dn = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	Fn10157(m, b+1392, b+448, 188632, 5320608)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ce
	Fn10157(m, b+1216, b+432, 111736, 5320680)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cf
	if S&4294967167 != 67 {
		goto x
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ch
y:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ck
	do = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4694248758873948160
	Fn10143(m, b+1216, 3, b+1056)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = V
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	Fn9870(m, l0, b+400, b+384, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
l:
	if J == 0 {
		goto e
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	ar = Fn10003(m, b+800)
	a = m.M
	if ar == 0 {
		goto e
	}
	goto d
g:
	Fn10017(m, 42, 97192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bF
	Fn9072(m, b+1216, b+688)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto p
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto s
t:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b3
	Fn10157(m, b+1232, b+624, 111680, 6285408)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b9
	Fn9870(m, b+1296, b+608, b+592, b+576)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto w
u:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	h = Fn10049(m, aG, 72)
	a = m.M
	i = d + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bW
	Fn10109(m, h, B, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(h)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	Fn9301(m, b+1280, b+480, b+464)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
x:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cj
	Fn9072(m, b+1216, b+416)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto y
f:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	Fn10157(m, b+1376, b+336, 97528, 5320824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if ct&4294967167 != 67 {
		goto z
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cv
A:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4694248896312901632
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4694249583507668992
	Fn10143(m, b+1216, 3, b+1008)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cA
	Fn10157(m, b+1344, b+304, 128032, 5320896)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if p == 0 {
		goto B
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if p != 7 {
		w = v
		r = p
		goto i
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		w = v
		r = p
		goto i
	}
B:
	w = float64(0)
	r = 7
i:
	E = 4
	Fn9120(m, b+1328, E)
	a = m.M
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	f = d + base.I32_trunc_sat_f64_u(ds)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cy)
	aV = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aV)
	aW = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dr
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if F != 0 {
		goto C
	}
	aX = Fn10115(m, 698792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aX)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn9394(m, b+1216, b+288, 2460120, b+272)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
D:
	if base.I32_wrap_i64(o) != 72 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+D)+12))
	if aZ == 0 {
		goto F
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	Fn10157(m, b+1264, b+192, 111680, 5320968)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	Fn9870(m, b+1296, b+176, b+160, b+144)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
G:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cS
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	H = d + a6
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[27]))))
	dt = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	Fn10157(m, b+1392, b+80, 188632, 5321040)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	Fn10157(m, b+1360, b+64, 97528, 5321112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if c6&4294967167 != 67 {
		goto I
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c8
j:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 0
	db = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = db
	du = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4694248758873948160
	Fn10143(m, b+1216, 3, b+928)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = af
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
z:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	Fn9072(m, b+1216, b+320)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto A
C:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(F)
	goto D
E:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	Fn10157(m, b+1232, b+256, 111680, 6285480)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c0
	Fn9870(m, b+1312, b+240, b+224, b+208)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto H
F:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	j = Fn10049(m, a2, 72)
	a = m.M
	k = d + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cN
	Fn10109(m, j, G, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(j)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	Fn9301(m, b+1296, b+112, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto G
I:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	Fn9072(m, b+1216, b+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aY, b, aZ, a0, a1, a2, a3, F, f, g, a4, h, t, a5, G, H int32
	var I, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, J, e, i, bg, j int32
	var u, bh, K, L, N, bi, bj, bk, O, k, bl, l, v, bm, P, Q int32
	var R, bn, bo, bp, S, d, bq, n, br, o, w, bs, T, U, V, bt int32
	var bu, bv, W, p, bw, q, x, bx, X, Y, Z, by, y, aa, ab, bz int32
	var bA, bB, bC, bD, bE, bF, bG, ac, r, bH, s, z, bI, ad, ae, af int32
	var bJ, bK, ag, bL, bM, bN, bO int32
	var c, ah, ai, bP, bQ, aj, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var A, B, ak, al, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var am, cd, ce, C, cf, cg, ch, an, ao, ci, cj, ap, ck, cl, cm, cn int64
	var co, cp, aq, ar, cq, cr, as, cs, ct, cu, cv, cw, cx, at, au, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, av, aw, ax, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, ay, az, aA, aB, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, aC, c3, c4, aD, c5, c6, c7, aE, aF, c8, c9 int64
	var da, db, aG, aH, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, D, E, dq, dr, ds, dt, aI, du, dv, dw, aJ, aK, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var aL, aM, dL, dM, aN, aO, aP, aQ, dN, dO, aR, aS, dP, dQ, dR, dS float64
	var aT, aU, dT, dU, aV, dV, aW, aX, dW, dX, dY, dZ float64
	aY = m.G0
	b = aY - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aZ-(b+1280)) < 131073 {
		goto e
	}
	Fn8678(m, b+1280)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
e:
	c = 0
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
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if a1 != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
r:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	ai = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ai
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	Fn9906(m, b+1136, b+960, b+944)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(aj+-1) {
		goto s
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto f
	}
d:
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	ba = Fn10129(m, b+816, 98528, 19)
	a = m.M
	if ba == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4681612209174872064
u:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = C
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cf
	if 1 < uint64(C+-1) {
		goto v
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto g
	}
b:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	S = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = Fn10129(m, b+560, 100056, 17)
	a = m.M
	if bq == S {
		goto c
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cG == 7 {
		goto w
	}
	n = 0
x:
	if n == 0 {
		o = S
		goto y
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = br
y:
	if o == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[30])))
	if int32(uint32(w)>>16) != o {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	T = d + bs
	U = w & 65535
	V = U << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cH
	dS = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dS
z:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	Fn10157(m, b+1248, b+528, 263464, 3559344)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(ax+-1) {
		goto A
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto i
	}
c:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dl
	ac = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto B
	}
	r = ac
C:
	if r == 0 {
		s = ac
		goto D
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bH
D:
	if s == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[31])))
	if int32(uint32(z)>>16) != s {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ad = d + bI
	ae = z & 65535
	af = ae << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dn
	dY = *(*float64)(unsafe.Add(a, uint32(ad+af+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dY
k:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dt
	Fn9870(m, b+1104, b+192, b+176, b+160)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l1)
	ag = d + l1
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	dZ = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	du = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = du
	Fn10157(m, b+1232, b+144, 376, 3559776)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dw
	Fn8763(m, b+992, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aJ
	aK = 4688546279255441408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	dx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	Fn9218(m, b+1216, b+112, b+96, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dK
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
l:
	m.G0 = b + 3328
	return
a:
	return
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bW
	F = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	dL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto F
	}
	g = F
G:
	if g == 0 {
		h = F
		goto H
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = a4
H:
	if h == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[32])))
	if int32(uint32(t)>>16) != h {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	G = f + a5
	H = t & 65535
	I = H << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bY
	dM = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dM
I:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = A
	ak = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b1
	Fn9870(m, b+1200, b+896, b+880, b+864)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if a8 == 0 {
		goto E
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b6
	Fn9166(m, b+1184, b+848, 127960, b+832, 3559056, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
s:
	if aj == 0 {
		goto d
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
	a3 = Fn10003(m, b+928)
	a = m.M
	if a3 == 0 {
		goto d
	}
	goto f
F:
	g = base.I32_trunc_sat_f64_u(dL)
	goto G
m:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b0
	Fn9162(m, b+1104, b+912, 306056, 3558984)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto I
t:
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ca
	bb = Fn10129(m, b+800, 98440, 11)
	a = m.M
	if bb != 0 {
		goto J
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cc
	bc = Fn10129(m, b+784, 98576, 18)
	a = m.M
	if bc == 0 {
		goto K
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 4682188353267826688
L:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ce
	goto u
K:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = am
	goto L
g:
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = an
	ao = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ao
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	Fn9906(m, b+1072, b+752, b+736)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(ap+-1) {
		goto M
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto b
	}
n:
	J = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto N
	}
	i = J
O:
	if i == 0 {
		j = J
		goto P
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = bg
P:
	if j == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[33])))
	if int32(uint32(u)>>16) != j {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	K = e + bh
	L = u & 65535
	N = L << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cn
	dO = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dO
Q:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cr
	Fn9881(m, b+1040, b+688, b+672)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(as+-1) {
		goto R
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto b
	}
S:
	O = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto T
	}
	k = O
U:
	if k == 0 {
		l = O
		goto V
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(e+k)+6)))
	l = bl
V:
	if l == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+l<<2&28)+uint32(_consts[34])))
	if int32(uint32(v)>>16) != l {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+k)+12))
	P = e + bm
	Q = v & 65535
	R = Q << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cv
	dQ = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dQ
W:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cD
	Fn9876(m, l0, b+624, b+608, b+592, b+576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto l
v:
	if C == 0 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ch
	bd = Fn10003(m, b+768)
	a = m.M
	if bd == 0 {
		goto b
	}
	goto g
M:
	if ap == 0 {
		goto n
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	bf = Fn10003(m, b+720)
	a = m.M
	if bf != 0 {
		goto b
	}
	goto n
N:
	i = base.I32_trunc_sat_f64_u(dN)
	goto O
o:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cp
	Fn9162(m, b+1104, b+704, 268040, 3559128)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto Q
R:
	if as == 0 {
		goto b
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ct
	bk = Fn10003(m, b+656)
	a = m.M
	if bk == 0 {
		goto b
	}
	goto S
T:
	k = base.I32_trunc_sat_f64_u(dP)
	goto U
p:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cx
	Fn9162(m, b+1104, b+640, 245008, 3559200)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto W
w:
	n = base.I32_trunc_sat_f64_u(dR)
	goto x
h:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cJ
	Fn9162(m, b+1104, b+544, 245536, 3559272)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto z
i:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cN
	W = 0
	dT = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto X
	}
	p = W
Y:
	if p == 0 {
		q = W
		goto Z
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bw
Z:
	if q == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[35])))
	if int32(uint32(x)>>16) != q {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	X = d + bx
	Y = x & 65535
	Z = Y << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cP
	dU = *(*float64)(unsafe.Add(a, uint32(X+Z+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dU
aa:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = az
	aA = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aA
	aV = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aV
	y = d + l1
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+1232)))
	dV = *(*float64)(unsafe.Add(a, uint32(ab)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aB
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cS
	Fn10157(m, b+1152, b+480, 301536, 3559488)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c0
	Fn9876(m, b+1104, b+464, b+448, b+432, b+416)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c2
	Fn10157(m, b+1264, b+400, 135424, 3559560)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(aC+-1) {
		goto ab
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		goto c
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aV
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	dW = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c5
	Fn10157(m, b+1216, b+368, 376, 3559632)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	Fn8763(m, b+1024, b+352)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	aF = 4688546279255441408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = db
	Fn9218(m, b+1104, b+336, b+320, b+304)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	Fn9933(m, l0, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto l
A:
	if ax == 0 {
		goto c
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	bv = Fn10003(m, b+512)
	a = m.M
	if bv == 0 {
		goto c
	}
	goto i
X:
	p = base.I32_trunc_sat_f64_u(dT)
	goto Y
q:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cR
	Fn9162(m, b+1104, b+496, 245448, 3559416)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto aa
ab:
	if aC == 0 {
		goto c
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c4
	bC = Fn10003(m, b+384)
	a = m.M
	if bC == 0 {
		goto c
	}
	goto ac
B:
	r = base.I32_trunc_sat_f64_u(dX)
	goto C
j:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dp
	Fn9162(m, b+1104, b+208, 308824, 3559704)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, b, aX, aY, g, d, aZ, a0, a1, a2, a3, I, u, e, J, a4 int32
	var a5, K, a6, v, a7, a8, a9, L, ba, bb, h, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, N, bo, bp, bq, br, O, bs, bt, bu int32
	var bv, bw, P, w, f, Q, bx, by, R, bz, bA, x, bB, bC, bD, S int32
	var bE, i, bF, bG, bH, bI, bJ, T, bK, U, V, bL, y, p, bM int32
	var c, W, bN, bO, bP, X, Y, Z, bQ, bR, bS, bT, aa, bU, bV, bW int64
	var bX, bY, ab, ac, bZ, b0, b1, b2, ad, j, b3, b4, b5, b6, k, ae int64
	var af, b7, b8, ag, ah, b9, ai, ca, aj, ak, al, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, am, an, ck, cl, cm, cn, co, cp, ao, cq, ap, aq int64
	var cr, cs, ar, as, at, au, ct, cu, cv, cw, av, aw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, ax, cK, cL, cM, cN, cO, cP int64
	var ay, az, z, aA, aB, aC, cQ, cR, cS, cT, l, cU, A, aD, cV, cW int64
	var B, cX, cY, C, n, aE, aF, cZ, c0, o, aG, aH, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, aI, da, db, D, dc, dd, de, r, df, dg, dh int64
	var aJ int64
	var di, q, dj, dk, dl, dm, dn, aK, do, E, aL, dp, dq, aM, aN, dr float64
	var aO, aP, ds, dt, aQ, du, F, G, dv, aR, aS, s, dw, dx, aT, aU float64
	var H, dy, t, dz, aV float64
	aW = m.G0
	b = aW - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aX-(b+1216)) < 131073 {
		goto p
	}
	Fn8678(m, b+1216)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	di = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	q = base.F64_convert_i32_u(l1)
	Fn9900(m, b+1200, b+816, b+800)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if a0 != 0 {
		goto q
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(dj) != 0 {
		goto q
	}
	X = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = q
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	dk = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dk
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	dl = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	Fn4852(m, b+1200, b, b+784, b+768, b+752)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dm
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	Fn9901(m, b+944, b+736, b+720, b+704)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
q:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1208)))
	if ac == 72 {
		goto w
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	Fn9115(m, b+1184, b+688)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	Fn10116(m, b+672)
	a = m.M
w:
	I = base.I32_trunc_sat_f64_u(dn)
	u = g + I
	e = 0
	ad = 0
	aK = float64(0)
b:
	if ac != 72 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J <= e {
		goto r
	}
	if uint32(J) <= uint32(e) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a4) <= uint32(e) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+a5+e<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = j
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ah
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b9
	if base.I32_wrap_i64(ah) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(I)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	Fn9424(m, b+1136, b+624, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
z:
	h = e + 1
g:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = q
	al = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	dp = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = al
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	Fn10157(m, b+1088, b+608, 127048, 5083440)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	Fn10157(m, b+1072, b+592, 622128, 5083512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	Fn9900(m, b+1104, b+576, b+560)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	Fn10157(m, b+944, b+544, 622144, 5083584)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	Fn10157(m, b+1120, b+528, 139696, 5083656)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	bh = Fn10129(m, b+512, 123728, 2)
	a = m.M
	if bh != 0 {
		goto s
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cn
	bi = Fn10129(m, b+496, 598360, 6)
	a = m.M
	if bi != 0 {
		goto s
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cp
	bj = Fn10129(m, b+368, 123736, 6)
	a = m.M
	if bj == 0 {
		e = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = q
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	dq = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	Fn10157(m, b+944, b+352, 673000, 5083944)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ap
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	Fn10157(m, b+944, b+336, 622144, 5084016)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn10157(m, b+944, b+320, 97168, 5084088)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = au
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn9870(m, b+880, b+304, b+288, b+272)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(av+-1) {
		goto A
	}
	N = 1
	aM = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == N {
		y = N
		goto h
	}
t:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cP
	Fn10157(m, b+944, b+240, 622144, 5084160)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn10157(m, b+944, b+224, 142104, 5084232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aA
	aC = z & 4294967295
	if aC == 72 {
		goto B
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	Fn9115(m, b+1040, b+208)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	Fn10116(m, b+192)
	a = m.M
B:
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	P = base.I32_trunc_sat_f64_u(ds)
	w = g + P
	f = 0
c:
	if aC != 72 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if Q <= f {
		goto i
	}
	if uint32(Q) <= uint32(f) {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bx) <= uint32(f) {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+by+f<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto D
	}
	B = 1
	F = base.F64_reinterpret_i64(l)
u:
	i = f + 1
	o = B
	s = F
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	Fn10157(m, b+944, b+128, 97168, 5084304)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if bG != 7 {
		goto E
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if base.I32_trunc_sat_f64_u(dw) == 0 {
		f = i
		goto c
	}
E:
	dx = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dx
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	Fn10157(m, b+976, b+112, 673000, 5084376)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	Fn10157(m, b+960, b+96, 97168, 5084448)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	Fn9870(m, b+832, b+80, b+64, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(aI+-1) {
		goto F
	}
	T = 1
	aT = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != T {
		f = i
		goto c
	}
	U = T
G:
	D = 2
	H = float64(1)
	V = U
H:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if dc != 0 {
		goto I
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto J
	}
I:
	Fn10117(m)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	Fn9116(m, b+944, b+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
J:
	if V == 0 {
		e = h
		ad = D
		aK = H
		goto b
	}
	p = 1
	r = D
	t = H
k:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if df != 0 {
		goto K
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(dz) == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	Fn9116(m, b+944, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
L:
	if p != 0 {
		goto M
	}
	aJ = 2
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	if p != 0 {
		goto O
	}
	aV = float64(0)
P:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = b + 3264
	return
a:
	return
r:
	p = 0
	r = 0
	t = float64(0)
	goto k
h:
	p = y
	r = 2
	t = float64(1)
	goto k
v:
	y = 1
	goto h
e:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ag
	goto f
x:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b4
	Fn9207(m, b+944, b+656)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b6
	do = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	v = g + base.I32_trunc_sat_f64_u(do)
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a7) < 3 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a8) <= 2 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+a9)+16))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(af+-1) {
		goto R
	}
	E = float64(0)
	aL = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.F64_gt(aL, E)|base.F64_lt(aL, E) != 1 {
		h = e
		goto g
	}
	p = 0
	r = 0
	t = E
	goto k
y:
	if j&4398046511104 != 0 {
		K = b + 944
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
l:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	goto m
Q:
	if k&4398046511104 != 0 {
		L = b + 912
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
R:
	if af == 0 {
		h = e
		goto g
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	ba = Fn10003(m, b+640)
	a = m.M
	if ba != 0 {
		goto r
	}
	h = e
	goto g
A:
	if av == 0 {
		goto t
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cN
	bt = Fn10003(m, b+256)
	a = m.M
	if bt != 0 {
		goto v
	}
	goto t
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = q
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	dr = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	Fn10157(m, b+1056, b+480, 673000, 5083728)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cB
	Fn10157(m, b+1024, b+464, 622144, 5083800)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cD
	Fn10157(m, b+1008, b+448, 97168, 5083872)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cJ
	Fn9870(m, b+896, b+432, b+416, b+400)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(ax+-1) {
		goto S
	}
	O = 1
	aO = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != O {
		e = h
		goto b
	}
	y = O
	goto h
S:
	if ax == 0 {
		e = h
		goto b
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	bs = Fn10003(m, b+384)
	a = m.M
	if bs == 0 {
		e = h
		goto b
	}
	goto v
i:
	D = ad
	H = aK
	V = 0
	goto H
T:
	U = 1
	goto G
C:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	Fn9207(m, b+944, b+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+952))
	G = *(*float64)(unsafe.Add(a, uint32(b)+944))
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	x = g + base.I32_trunc_sat_f64_u(dv)
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bB) < 3 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bC) <= 2 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+bD)+16))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aF+-1) {
		goto V
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto i
	}
	i = f
	o = C
	s = G
	goto j
d:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(P)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	cV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	Fn9424(m, b+944, b+144, f)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	du = *(*float64)(unsafe.Add(a, uint32(b)+944))
	B = cW
	F = du
	goto u
D:
	if l&4398046511104 == 0 {
		goto W
	}
	R = b + 944
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+944))
	A = cU
	aQ = dt
X:
	if base.I32_wrap_i64(A) != 0 {
		B = A
		F = aQ
		goto u
	}
	goto d
W:
	A = int64(uint64(l)>>43) & 255
	aQ = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto X
n:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	goto o
U:
	if n&4398046511104 != 0 {
		S = b + 848
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
V:
	if aF == 0 {
		i = f
		o = C
		s = G
		goto j
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	bE = Fn10003(m, b+160)
	a = m.M
	if bE != 0 {
		goto i
	}
	i = f
	o = C
	s = G
	goto j
F:
	if aI == 0 {
		f = i
		goto c
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	bK = Fn10003(m, b+32)
	a = m.M
	if bK == 0 {
		f = i
		goto c
	}
	goto T
M:
	aJ = r
	goto N
O:
	aV = t
	goto P
}
func Fn4934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, C, q, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, D, c, h, bb, i, r, bc, E, F, G, bd, H, I, s, be int32
	var bf, bg, J, f, bh, j, t, bi, K, L, N, O, bj, P, k, bk int32
	var l, u, bl, Q, R, S, bm, T, U, v, bn, bo, bp, V, g, bq int32
	var n, w, br, W, X, Y, Z, bs, bt, aa, ab, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, ac, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS int32
	var d, bT, bU, ad, ae, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, af int64
	var ag, b5, b6, ah, ai, aj, b7, b8, b9, ca, cb, cc, cd, ce, ak, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, o, al, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, am, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, p, an, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var ao, cX, cY, cZ, c0, c1, c2, c3, c4, x, c5, ap, c6, y, aq, ar int64
	var c7, c8, c9, da, as, db, dc, at, au, av, dd, de, df, dg, dh, di int64
	var dj, z, aw, ax, dk, dl, dm, dn, ay, do, dp, dq, dr, ds, dt, az int64
	var aA, du, dv, dw, dx, aB, aC, dy, dz, dA, dB, aD, aE, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, aF, e, aG, aH, aI, aJ, dM, dN int64
	var aK, aL, aM, aN, aO, aP, dO, A, aQ, dP, dQ, dR, B, aR, dS, dT float64
	var aS, aT, dU, aU, aV, dV, aW float64
	aX = m.G0
	b = aX - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+1232)) < 131073 {
		goto j
	}
	Fn8678(m, b+1232)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	d = 0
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
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bU
	Fn10157(m, b+1216, b+896, 427536, 4350120)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if ae != 1 {
		goto s
	}
	if ad != 1 {
		goto b
	}
	if base.F64_ne(aL, aK) != 0 {
		goto b
	}
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	Fn10157(m, b+3280, b+816, 5336, 4350192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = af
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b6
	Fn10157(m, b+3280, b+800, 487968, 4350264)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ah
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aj+-1) {
		goto t
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto k
	}
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(ak+-1) {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto l
	}
i:
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cm
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cn == 7 {
		goto v
	}
	h = D
w:
	if h == 0 {
		i = D
		goto x
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bb
x:
	if i == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(r)>>16) != i {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + bc
	F = r & 65535
	G = F << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	o = co
	H = E + G + r&65528 + 8
y:
	A = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = A
	aQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if al != 1 {
		goto z
	}
	if o != 1 {
		goto c
	}
	if base.F64_eq(aQ, A) != 0 {
		goto e
	}
c:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cI
	P = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto A
	}
	k = P
B:
	if k == 0 {
		l = P
		goto C
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bk
C:
	if l == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[37])))
	if int32(uint32(u)>>16) != l {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	Q = c + bl
	R = u & 65535
	S = R << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	p = cK
	T = Q + S + u&65528 + 8
D:
	B = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = B
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if an != 1 {
		goto E
	}
	if p != 1 {
		goto d
	}
	if base.F64_eq(aR, B) != 0 {
		goto f
	}
d:
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c4
	Fn10157(m, b+3280, b+464, 427536, 4350768)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = x
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c5
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aa = base.I32_wrap_i64(x)
	if aa != 72 {
		goto F
	}
	ab = base.I32_trunc_sat_f64_u(aS)
	bu = *(*int32)(unsafe.Add(a, uint32(c+ab)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bu)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c6
	Fn9067(m, b+3280, b+320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aT
	if base.I32_wrap_i64(y) != 4 {
		goto G
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aq
	ar = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	Fn9085(m, b+1136, b+288)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	Fn9070(m, b+1120, 1, b+272, b+256)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
H:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(ab)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = au
	av = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	df = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = df
	Fn9083(m, b+3280, b+240, b+224, b+208)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
I:
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG == 0 {
		goto J
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = az
	aA = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aA
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn9166(m, b+3280, b+192, 5336, b+176, 4350912, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dx
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aB
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn9166(m, b+3280, b+160, 487968, b+144, 4350984, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dB
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aD
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	Fn9166(m, b+3280, b+128, 427536, b+112, 4351056, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dF
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK == 0 {
		goto K
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	Fn10004(m, l0, b+96, b+80)
	a = m.M
L:
	m.G0 = b + 3296
	return
a:
	return
b:
	aF = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aF
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e
	aG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aG
	aH = 4692127251188154368
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	aJ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+1088, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	Fn10015(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	C = base.I32_wrap_i64(ad)
	q = base.I32_wrap_i64(ae)
	if q&-129 != 67 {
		goto M
	}
	if C&-129 == 67 {
		goto N
	}
M:
	if q != C {
		goto b
	}
	if q != 4 {
		goto O
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bY
	a1 = Fn10146(m, b+880, b+864)
	a = m.M
	if a1 != 0 {
		goto b
	}
	goto g
O:
	if base.I32_trunc_sat_f64_u(aL) != base.I32_trunc_sat_f64_u(aK) {
		goto b
	}
	goto g
N:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b2
	a2 = Fn10130(m, b+848, b+832)
	a = m.M
	if a2 != 0 {
		goto g
	}
	goto b
J:
	Fn10017(m, 42, 96824)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn10017(m, 42, 96824)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if a6 == 0 {
		goto T
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cc
	Fn9166(m, b+3280, b+768, 487968, b+752, 4350336, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ce
	goto h
t:
	if aj == 0 {
		goto h
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	a5 = Fn10003(m, b+784)
	a = m.M
	if a5 == 0 {
		goto h
	}
	goto k
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if a9 == 0 {
		goto S
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	Fn9166(m, b+3280, b+720, 5336, b+704, 4350408, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto i
u:
	if ak == 0 {
		goto i
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cg
	a8 = Fn10003(m, b+736)
	a = m.M
	if a8 == 0 {
		goto i
	}
	goto l
v:
	h = base.I32_trunc_sat_f64_u(dO)
	goto w
m:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	Fn9162(m, b+3280, b+688, 487888, 4350480)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	o = cr
	H = b + 3280
	goto y
e:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto R
	}
	J = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto U
	}
	f = J
V:
	if f == 0 {
		j = J
		goto W
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	j = bh
W:
	if j == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(t)>>16) != j {
		goto o
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	bi = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + bi
	L = t & 65535
	N = 3
	O = L << (uint(N) % 32)
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(K+O+t&65528)+8)) = dQ
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(am)
	if uint32(base.I32_wrap_i64(am)) < uint32(N) {
		goto p
	}
	Fn10056(m, f)
	a = m.M
p:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cG
	goto c
z:
	I = base.I32_wrap_i64(o)
	s = base.I32_wrap_i64(al)
	if s&-129 != 67 {
		goto X
	}
	if I&-129 == 67 {
		goto Y
	}
X:
	if s != I {
		goto c
	}
	if s != 4 {
		goto Z
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cv
	be = Fn10146(m, b+672, b+656)
	a = m.M
	if be == 0 {
		goto e
	}
	goto c
Y:
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cz
	bf = Fn10130(m, b+640, b+624)
	a = m.M
	if bf == 0 {
		goto c
	}
	goto e
Z:
	if base.I32_trunc_sat_f64_u(aQ) == base.I32_trunc_sat_f64_u(A) {
		goto e
	}
	goto c
U:
	f = base.I32_trunc_sat_f64_u(dP)
	goto V
o:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	Fn9166(m, b+3280, b+608, 487888, b+592, 4350552, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto p
A:
	k = base.I32_trunc_sat_f64_u(dR)
	goto B
n:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cM
	Fn9162(m, b+3280, b+576, 151160, 4350624)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	p = cN
	T = b + 3280
	goto D
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp == 0 {
		goto Q
	}
	V = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == 7 {
		goto aa
	}
	g = V
ab:
	if g == 0 {
		n = V
		goto ac
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	n = bq
ac:
	if n == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[39])))
	if int32(uint32(w)>>16) != n {
		goto q
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	br = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	W = c + br
	X = w & 65535
	Y = 3
	Z = X << (uint(Y) % 32)
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(W+Z+w&65528)+8)) = dT
	*(*uint8)(unsafe.Add(a, uint32(W+X+Z&524224))) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < uint32(Y) {
		goto r
	}
	Fn10056(m, g)
	a = m.M
r:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c2
	goto d
E:
	U = base.I32_wrap_i64(p)
	v = base.I32_wrap_i64(an)
	if v&-129 != 67 {
		goto ad
	}
	if U&-129 == 67 {
		goto ae
	}
ad:
	if v != U {
		goto d
	}
	if v != 4 {
		goto af
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cR
	bn = Fn10146(m, b+560, b+544)
	a = m.M
	if bn == 0 {
		goto f
	}
	goto d
ae:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cV
	bo = Fn10130(m, b+528, b+512)
	a = m.M
	if bo == 0 {
		goto d
	}
	goto f
af:
	if base.I32_trunc_sat_f64_u(aR) == base.I32_trunc_sat_f64_u(B) {
		goto f
	}
	goto d
aa:
	g = base.I32_trunc_sat_f64_u(dS)
	goto ab
q:
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c0
	Fn9166(m, b+3280, b+496, 151160, b+480, 4350696, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto r
F:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dh
	Fn9872(m, b+1168, b+448)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dj
	Fn9067(m, b+3280, b+432)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aS
	z = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = z
	aV = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aV
	if base.I32_wrap_i64(z) != 4 {
		goto ag
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aw
	ax = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	Fn9085(m, b+1120, b+400)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dn
	Fn9070(m, b+1104, 1, b+384, b+368)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
ah:
	if aa == 0 {
		goto P
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dt
	ac = 352
	Fn9166(m, b+3280, b+ac, ac, b+336, 4350840, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto I
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4607182418800017408
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	if y == as {
		aU = aT
		goto ai
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	Fn9067(m, b+3280, b+304)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	aU = dU
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_add(aU, float64(-1))
	goto H
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4607182418800017408
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	if z == ay {
		aW = aV
		goto aj
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	Fn9067(m, b+3280, b+416)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	aW = dV
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_add(aW, float64(-1))
	goto ah
K:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
	goto L
}
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, O, c, q, P, Q, R, S, d, T, e, i, U int32
	var r, s, t, V, W, X, Y, u, f, Z, g, j, aa, v, w, x int32
	var ab, ac, ad, ae int32
	var h, y, af, ag, ah, z, A, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, k, l, aw, ax, ay, az, B, C, aA, aB, n int64
	var aC, aD, aE, aF, aG, aH, aI, o, p, aJ, aK, aL, aM, D, aN, aO int64
	var aP, E, F, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, G, H, aZ, a0, I, J, a1 float64
	K = m.G0
	b = K - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	q = c + l1
	aW = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aW
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	Fn10157(m, b+480, b+336, 376, 3618528)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	Fn8763(m, b+416, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	A = 4688763432801927168
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn9218(m, b+464, b+304, b+288, b+272)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn9870(m, b+512, b+256, b+240, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto j
	}
	d = 0
k:
	if d == 0 {
		e = O
		goto l
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = T
l:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[40])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + U
	s = i & 65535
	t = s << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	aY = *(*float64)(unsafe.Add(a, uint32(r+t+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aY
m:
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn9870(m, b+448, b+192, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn9878(m, b+432, b+144, b+128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	if 1 < uint64(n+-1) {
		goto n
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+432))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto e
	}
b:
	D = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(D+-1) {
		goto o
	}
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto f
	}
g:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
h:
	m.G0 = b + 2576
	return
a:
	return
j:
	d = base.I32_trunc_sat_f64_u(aX)
	goto k
d:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	Fn9162(m, b+384, b+208, 244632, 3618600)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
e:
	u = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto p
	}
	f = u
q:
	if f == 0 {
		g = u
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Z
r:
	if g == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[41])))
	if int32(uint32(j)>>16) != g {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + aa
	w = j & 65535
	x = w << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	a0 = *(*float64)(unsafe.Add(a, uint32(v+x+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a0
s:
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	Fn9870(m, l0, b+80, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
n:
	if n == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	Y = Fn10003(m, b+112)
	a = m.M
	if Y == 0 {
		goto b
	}
	goto e
p:
	f = base.I32_trunc_sat_f64_u(aZ)
	goto q
i:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	Fn9162(m, b+384, b+96, 280464, 3618672)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
f:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aP != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(a1, float64(1))
	goto h
o:
	if D == 0 {
		goto g
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	ad = Fn10003(m, b+32)
	a = m.M
	if ad == 0 {
		goto g
	}
	goto f
t:
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9558(m, b+384, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto h
}
func Fn5713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aL, a, aM, aN, aO, aP, aQ, aR, d, B, q, e, C, aS, aT, D int32
	var aU, r, aV, aW, aX, E, aY, aZ, a0, n, o, a1, F, a2, a3, G int32
	var s, a4, a5, a6, H, a7, a8, a9, t, ba, bb, bc, bd, be, bf, bg int32
	var I, J, h, K, u, bh, bi, bj, L, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, N, f, bC, O, bD int32
	var bE, bF, bG, bH int32
	var c, bI, bJ, bK, bL, P, Q, bM, bN, bO, bP, i, bQ, bR, bS, bT int64
	var j, R, S, bU, bV, bW, bX, bY, T, U, V, bZ, W, b0, b1, v int64
	var X, Y, b2, b3, Z, aa, w, ab, b4, b5, b6, b7, b8, p, k, ac int64
	var ad, ae, b9, ca, af, ag, cb, cc, cd, ah, x, ce, ai, cf, cg, aj int64
	var y, z, ch, ci, cj, ck, ak, cl, cm, cn, al, am, co, cp, cq, cr int64
	var cs, ct, l, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, an, ao, cK, ap, cL, cM, cN, aq, ar, as, at, cO, cP int64
	var cQ, cR, au, av, aw, ax, cS, cT, ay, cU, cV, az, aA, aB, aC, aD int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, aE, c7, c8, c9, da int64
	var db, dc, dd int64
	var de, df, aF, aG, dg, dh, di, dj, dk, dl, A, g, dm, aH, aI, dn float64
	var aJ, aK, do, dp, dq, dr float64
	aL = m.G0
	a = aL - 3216
	m.G0 = a
	if 33030144 <= uint32(a+1136) {
		goto o
	}
	aM = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aM-(a+1136)) < 131073 {
		goto o
	}
	Fn8678(m, a+1136)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	bI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bJ
	Fn10157(m, a+1120, a+752, 127048, 4849800)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bL
	Fn10157(m, a+1104, a+736, 622128, 4849872)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = P
	de = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	Q = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1112)))
	if Q == 72 {
		goto v
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bN
	Fn9115(m, a+1088, a+720)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bP
	Fn10116(m, a+704)
	b = m.M
v:
	aR = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	B = base.I32_trunc_sat_f64_u(de)
	q = d + B
	e = aR
p:
	if Q != 72 {
		goto w
	}
	C = *(*int32)(unsafe.Add(b, uint32(q)))
	if C <= e {
		goto d
	}
	if uint32(C) <= uint32(e) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aS) <= uint32(e) {
		goto e
	}
	aT = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+aT+e<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = i
f:
	V = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = V
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bZ
	if base.I32_wrap_i64(V) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = base.F64_convert_i32_u(B)
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = W
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b0
	Fn9424(m, a+1056, a+640, e)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
y:
	n = e + 1
g:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = b1
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = v
	X = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = X
	o = base.I32_wrap_i64(X)
	if uint32(o+-80) < 12 {
		ac = v
		goto q
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	Y = 0
	if o == 72 {
		p = Y
		goto h
	}
	if o == 195 {
		p = Y
		goto h
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = b3
	Fn9115(m, a+3200, a+624)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Z
	Fn10116(m, a+608)
	b = m.M
	di = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	F = base.I32_trunc_sat_f64_u(di)
	w = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	ab = w & 4294967295
	if ab != 0 {
		goto z
	}
	if F == 0 {
		p = w
		goto h
	}
z:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = b5
	Fn8912(m, a+3200, a+576)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = b7
	Fn9207(m, a+3200, a+560)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	dj = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	t = base.B2i32(ab == 0) | base.B2i32(F != 0)
	A = dj
	y = b8
	z = w
r:
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = A
	if z != 0 {
		goto A
	}
	if t == 0 {
		goto B
	}
A:
	Fn10117(m)
	b = m.M
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ci
	Fn9116(m, a+3200, a+480)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
B:
	g = float64(0)
C:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ck
	Fn10157(m, a+3200, a+464, 622176, 4849944)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ak
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cl
	if base.I32_wrap_i64(ak) != 72 {
		goto D
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	bc = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(dm))))
	aI = base.F64_convert_i32_u(bc)
E:
	if base.F64_lt(g, aI) == 0 {
		e = n
		goto p
	}
F:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ct
	Fn10157(m, a+992, a+400, 622176, 4850016)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = g
	I = *(*int32)(unsafe.Add(b, uint32(a)+1000))
	if I != 72 {
		goto G
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto s
	}
	h = base.I32_trunc_sat_f64_u(g)
H:
	if 2147483646 < uint32(h) {
		goto t
	}
	if base.F64_ne(g, base.F64_convert_i32_u(h)) != 0 {
		goto t
	}
	dn = *(*float64)(unsafe.Add(b, uint32(a)+992))
	K = base.I32_trunc_sat_f64_u(dn)
	u = d + K
	bh = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(bh) <= uint32(h) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(bi) <= uint32(h) {
		goto i
	}
	bj = *(*int32)(unsafe.Add(b, uint32(u)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+bj+h<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = l
j:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ao
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cK
	if base.I32_wrap_i64(ao) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(K)
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	cL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cL
	Fn9424(m, a+944, a+288, h)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
J:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cN
k:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aq
	Fn10157(m, a+3200, a+272, 3152, 4850088)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = as
	Fn10157(m, a+976, a+256, 139696, 4850160)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cP
	bq = Fn10129(m, a+240, 599464, 10)
	b = m.M
	if bq == 0 {
		goto b
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cR
	Fn10157(m, a+3200, a+224, 3152, 4850520)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = au
	Fn10157(m, a+3200, a+208, 599480, 4850592)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aw
	Fn10157(m, a+928, a+192, 183536, 4850664)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cT
	Fn5699(m, a+3200, a+176)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if 1 < uint64(ay+-1) {
		goto K
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto u
	}
b:
	g = base.F64_add(g, float64(1))
	goto C
a:
	return
L:
	Fn10017(m, 42, 96824)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = U
	goto f
d:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if bW != 0 {
		goto M
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		goto N
	}
M:
	Fn10117(m)
	b = m.M
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bY
	Fn9116(m, a+3200, a+656)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
N:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
	m.G0 = a + 3216
	return
w:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bR
	Fn9207(m, a+3200, a+688)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bT
	df = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	r = d + base.I32_trunc_sat_f64_u(df)
	aV = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(aV) < 3 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(aW) <= 2 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(b, uint32(r)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+aX)+16))
	if j == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(j) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = j
m:
	S = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(S+-1) {
		goto P
	}
	aF = *(*float64)(unsafe.Add(b, uint32(a)+848))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		n = e
		goto g
	}
	goto d
x:
	if i&4398046511104 != 0 {
		D = a + 3200
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto f
l:
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = R
	goto m
O:
	if j&4398046511104 != 0 {
		E = a + 848
		*(*int64)(unsafe.Add(b, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto m
P:
	if S == 0 {
		n = e
		goto g
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bV
	aY = Fn10003(m, a+672)
	b = m.M
	if aY == 0 {
		n = e
		goto g
	}
	goto d
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = x
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ce
	if base.I32_wrap_i64(x) != 0 {
		aj = x
		goto Q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(G)
	ai = 72
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ai
	cf = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cf
	Fn9424(m, a+1024, a+592, 1)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	aj = cg
Q:
	dl = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	t = 0
	A = dl
	y = aj
	z = p
	goto r
n:
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ah
	goto c
q:
	if o&-129 != 67 {
		goto R
	}
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ad
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ae
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ae
	Fn9060(m, a+3200, a+512, a+496)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
S:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	dk = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	t = 0
	A = dk
	y = cd
	z = ac
	goto r
h:
	if o != 72 {
		ac = p
		goto q
	}
	G = base.I32_trunc_sat_f64_u(dh)
	s = d + G
	a4 = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(a4) < 2 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(a5) <= 1 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(s)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+a6)+8))
	if k == 0 {
		goto n
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3200)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		H = a + 3200
		*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
R:
	af = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = af
	ag = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ag
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ag
	Fn9878(m, a+3200, a+544, a+528)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto S
T:
	co = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cr
	be = Fn10149(m, a+432, a+416)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != -1 {
		e = n
		goto p
	}
	goto F
D:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cn
	Fn9872(m, a+3200, a+448)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	al = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = al
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = aH
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = am
	if al != am {
		goto T
	}
	aI = aH
	goto E
i:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = an
	goto j
G:
	if I&-129 != 67 {
		goto U
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cB
	Fn9060(m, a+3200, a+352, a+336)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cD
	goto k
s:
	if base.F64_gt(g, float64(0)) != 0 {
		goto V
	}
	J = 0
W:
	h = J
	goto H
V:
	J = -1
	goto W
t:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cx
	Fn9878(m, a+960, a+320, a+304)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto k
I:
	if l&4398046511104 != 0 {
		L = a + 3200
		*(*int64)(unsafe.Add(b, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
U:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cH
	Fn9878(m, a+3200, a+384, a+368)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cJ
	goto k
u:
	az = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = az
	Fn10157(m, a+3200, a+144, 3152, 4850736)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aB
	Fn10157(m, a+3200, a+128, 111688, 4850808)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aD
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cY
	do = *(*float64)(unsafe.Add(b, uint32(a)+928))
	Fn10157(m, a+912, a+112, 3152, 4850880)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c0
	Fn10157(m, a+3200, a+96, 459608, 4850952)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c2
	dp = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	Fn10157(m, a+896, a+80, 3152, 4851024)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c5
	Fn10157(m, a+3200, a+64, 128032, 4851096)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	N = 4
	Fn9120(m, a+880, N)
	b = m.M
	dr = *(*float64)(unsafe.Add(b, uint32(a)+880))
	f = d + base.I32_trunc_sat_f64_u(dr)
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(c3)
	bC = 195
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(bC)
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(aD)
	*(*uint8)(unsafe.Add(b, uint32(f)+19)) = uint8(c6)
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = do
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4681533044337672192
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = dp
	*(*float64)(unsafe.Add(b, uint32(f)+48)) = dq
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(N)
	O = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[42])))
	if O != 0 {
		goto X
	}
	bD = Fn10115(m, 645040)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(bD)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aE
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c9
	Fn9394(m, a+3200, a+48, 2397912, a+32)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
Y:
	bF = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if bF == 0 {
		goto L
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dd
	Fn9166(m, a+3200, a+16, 3152, a, 4851168, 1)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
K:
	if ay == 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cV
	bv = Fn10003(m, a+160)
	b = m.M
	if bv == 0 {
		goto b
	}
	goto u
X:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(O)
	goto Y
}
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, a2, a3, c, v, w, a4, a5, K, L, a6, a7, a8, a9, N int32
	var f, ba, g, x, bb, O, P, Q, bc, R, h, bd, i, y, be, S int32
	var T, U, bf, bg, bh, V, j, bi, k, z, bj, W, X, Y, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, Z, e, bw, l, A, bx int32
	var aa, ab, ac, ad, by, ae, n, bz, o, B, bA, af, ag, ah, bB, bC int32
	var bD, ai, p, bE, q, C, bF, aj, ak, al, bG, bH, bI, am, r, bJ int32
	var s, D, bK, an, ao, ap, bL, bM, aq, t, bN, u, E, bO, ar, as int32
	var at, bP, bQ, bR, bS, bT, bU, bV int32
	var d, au, av, aw, bW, bX, ax, bY, bZ, ay, b0, b1, b2, az, aA, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aB int64
	var aC, cj, ck, cl, cm, aD, aE, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, aF, aG, aH, cz, cA, cB, cC, cD, cE, cF, aI, cG, cH int64
	var cI, cJ, aJ, cK, cL, aK, cM, cN, F, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, aL, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aM, aN int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, G, H int64
	var dm, dn, do, dp, aO, dq, dr, ds, dt, du, dv, aP, aQ, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, I, J, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, aR, aS, dX, dY, dZ, d0, d1, d2, d3, aT, aU, aV, aW, aX, aY float64
	var d4, d5, d6, d7, d8, d9, aZ, a0, ea, eb, ec, ed float64
	a1 = m.G0
	b = a1 - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a2-(b+1040)) < 131073 {
		goto h
	}
	Fn8678(m, b+1040)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
h:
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn10114(m, l1, 1)
	a = m.M
	w = c + v
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = dW
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto v
	}
	Fn10056(m, v)
	a = m.M
v:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = av
	aw = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aw
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = av
	Fn9906(m, b+880, b+800, b+784)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(ax+-1) {
		goto w
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto b
	}
x:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ce
	N = 0
	dY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto y
	}
	f = N
z:
	if f == 0 {
		g = N
		goto A
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ba
A:
	if g == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[43])))
	if int32(uint32(x)>>16) != g {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	O = c + bb
	P = x & 65535
	Q = P << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cg
	dZ = *(*float64)(unsafe.Add(a, uint32(O+Q+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = dZ
B:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aB
	R = 0
	d0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto C
	}
	h = R
D:
	if h == 0 {
		i = R
		goto E
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bd
E:
	if i == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[44])))
	if int32(uint32(y)>>16) != i {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	S = c + be
	T = y & 65535
	U = T << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ck
	d1 = *(*float64)(unsafe.Add(a, uint32(S+U+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d1
F:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	Fn10157(m, b+944, b+720, 128016, 3615072)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cp
	Fn9870(m, b+960, b+704, b+688, b+672)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cu
	V = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto G
	}
	j = V
H:
	if j == 0 {
		k = V
		goto I
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bi
I:
	if k == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[45])))
	if int32(uint32(z)>>16) != k {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	W = c + bj
	X = z & 65535
	Y = X << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cw
	d3 = *(*float64)(unsafe.Add(a, uint32(W+Y+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d3
J:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aF
	bl = *(*int32)(unsafe.Add(a, _consts[25]))
	bm = Fn10113(m, bl+2432, v)
	a = m.M
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aH
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bm)
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	cD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cB
	Fn9870(m, b+928, b+640, b+624, b+608)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	Fn10157(m, b+1024, b+592, 268408, 3615288)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aI+-1) {
		goto K
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto c
	}
d:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
l:
	m.G0 = b + 3104
	return
a:
	return
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(K)
	L = c + K
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	dX = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	Fn10157(m, b+992, b+112, 376, 3614856)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	Fn8763(m, b+848, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = 4688569643877531648
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	Fn9218(m, b+976, b+80, b+64, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto l
w:
	if ax == 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bZ
	a5 = Fn10003(m, b+768)
	a = m.M
	if a5 != 0 {
		goto x
	}
	goto b
y:
	f = base.I32_trunc_sat_f64_u(dY)
	goto z
i:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ci
	Fn9162(m, b+3088, b+752, 262288, 3614928)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto B
C:
	h = base.I32_trunc_sat_f64_u(d0)
	goto D
j:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cm
	Fn9162(m, b+3088, b+736, 245536, 3615000)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto F
G:
	j = base.I32_trunc_sat_f64_u(d2)
	goto H
k:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cy
	Fn9162(m, b+3088, b+656, 268336, 3615144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto J
e:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cN
	Fn10157(m, b+3088, b+528, 268376, 3615432)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = F
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cO
	if 1 < uint64(F+-1) {
		goto N
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto m
	}
f:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c3
	ae = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 7 {
		goto O
	}
	n = ae
P:
	if n == 0 {
		o = ae
		goto Q
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bz
Q:
	if o == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[46])))
	if int32(uint32(B)>>16) != o {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	af = c + bA
	ag = B & 65535
	ah = ag << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c5
	d7 = *(*float64)(unsafe.Add(a, uint32(af+ah+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d7
R:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aM
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c9
	Fn10157(m, b+976, b+432, 45288, 3615720)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dc
	Fn9870(m, b+912, b+416, b+400, b+384)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dh
	ai = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto S
	}
	p = ai
T:
	if p == 0 {
		q = ai
		goto U
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bE
U:
	if q == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[47])))
	if int32(uint32(C)>>16) != q {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aj = c + bF
	ak = C & 65535
	al = ak << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dj
	d9 = *(*float64)(unsafe.Add(a, uint32(aj+al+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = d9
V:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	Fn9870(m, b+816, b+352, b+336, b+320)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(aO+-1) {
		goto W
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto p
	}
g:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	aq = 0
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dC == 7 {
		goto X
	}
	t = aq
Y:
	if t == 0 {
		u = aq
		goto Z
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bN
Z:
	if u == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[48])))
	if int32(uint32(E)>>16) != u {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ar = c + bO
	as = E & 65535
	at = as << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dD
	ed = *(*float64)(unsafe.Add(a, uint32(ar+at+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ed
r:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dJ
	Fn9870(m, b+896, b+208, b+192, b+176)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dN
	Fn10157(m, b+3088, b+160, 214592, 3616008)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dP
	bS = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bS == 0 {
		goto L
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	Fn9166(m, b+3088, b+144, 127960, b+128, 3616080, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	goto l
c:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cJ
	Fn10157(m, b+1008, b+560, 268392, 3615360)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(aJ+-1) {
		goto aa
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto d
	}
	goto e
K:
	if aI == 0 {
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cH
	bp = Fn10003(m, b+576)
	a = m.M
	if bp != 0 {
		goto d
	}
	goto c
aa:
	if aJ == 0 {
		goto e
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cL
	br = Fn10003(m, b+544)
	a = m.M
	if br == 0 {
		goto e
	}
	goto d
m:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cU
	Fn10157(m, b+992, b+496, 268424, 3615504)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bv == 0 {
		goto M
	}
	Z = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cV == 7 {
		goto ab
	}
	e = Z
ac:
	if e == 0 {
		l = Z
		goto ad
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = bw
ad:
	if l == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[49])))
	if int32(uint32(A)>>16) != l {
		goto s
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	bx = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aa = c + bx
	ab = A & 65535
	ac = 3
	ad = ab << (uint(ac) % 32)
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(aa+ad+A&65528)+8)) = d5
	*(*uint8)(unsafe.Add(a, uint32(aa+ab+ad&524224))) = uint8(aL)
	if uint32(base.I32_wrap_i64(aL)) < uint32(ac) {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c1
	goto f
N:
	if F == 0 {
		goto f
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cQ
	bt = Fn10003(m, b+512)
	a = m.M
	if bt == 0 {
		goto f
	}
	goto m
ab:
	e = base.I32_trunc_sat_f64_u(d4)
	goto ac
s:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cZ
	Fn9166(m, b+3088, b+480, 245536, b+464, 3615576, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto t
O:
	n = base.I32_trunc_sat_f64_u(d6)
	goto P
n:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c7
	Fn9162(m, b+3088, b+448, 262328, 3615648)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto R
S:
	p = base.I32_trunc_sat_f64_u(d8)
	goto T
o:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dl
	Fn9162(m, b+3088, b+368, 308560, 3615792)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto V
p:
	am = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ds == 7 {
		goto ae
	}
	r = am
af:
	if r == 0 {
		s = am
		goto ag
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bJ
ag:
	if s == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[50])))
	if int32(uint32(D)>>16) != s {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	an = c + bK
	ao = D & 65535
	ap = ao << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dt
	eb = *(*float64)(unsafe.Add(a, uint32(an+ap+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = eb
ah:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	dw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dz
	Fn9901(m, b+3088, b+272, b+256, b+240)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto g
W:
	if aO == 0 {
		goto g
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	bI = Fn10003(m, b+304)
	a = m.M
	if bI == 0 {
		goto g
	}
	goto p
ae:
	r = base.I32_trunc_sat_f64_u(ea)
	goto af
u:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dv
	Fn9162(m, b+3088, b+288, 304832, 3615864)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ah
X:
	t = base.I32_trunc_sat_f64_u(ec)
	goto Y
q:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dF
	Fn9162(m, b+3088, b+224, 269176, 3615936)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn7770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, ay, g, d, e, az, aA, aB, x, y, aC, aD, z, aE int32
	var A, aF, aG, aH, aI, aJ, B, aK, C, aL, aM, aN, aO, aP, D, aQ int32
	var h, aR, aS, aT, aU, aV, aW, E, aX, aY, aZ, a0, F, a1, a2, a3 int32
	var a4, i, a5, a6, a7, a8, a9, ba, j, bb, bc, bd, be, bf, bg, G int32
	var bh, bi, bj, w, bk, bl, bm, bn int32
	var c, H, I, bo, bp, J, bq, k, br, bs, bt, bu, bv, bw, K, L int64
	var bx, by, N, bz, l, bA, bB, bC, bD, bE, bF, O, P, bG, bH, Q int64
	var bI, bJ, bK, R, bL, n, S, T, bM, bN, o, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, U, V, bW, bX, W, bY, p, bZ, b0, b1, b2, b3, b4 int64
	var X, Y, b5, b6, Z, b7, q, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, aa, ab, cm, cn, ac, co, cp, cq, ad, cr, r int64
	var ae, af, cs, ct, s, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, ag int64
	var ah, cE, cF, ai, cG, cH, cI, aj, cJ, t, ak, al, cK, cL, u, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, am, an, cY, cZ, ao int64
	var c0, v, c1, c2, c3, c4, c5, c6, c7, c8, ap, aq, c9, da, db, dc int64
	var ar, as, dd, de, at, f, au, av, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv float64
	aw = m.G0
	b = aw - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ax-(b+1856)) < 131073 {
		goto e
	}
	Fn8678(m, b+1856)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if g|128 != 195 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = d + base.I32_trunc_sat_f64_u(dj)
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	switch az + -6 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if w < 6 {
		goto d
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dv) == 0) != 0 {
		goto d
	}
	if w|128 == 195 {
		goto d
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ap
	aq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aq
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn9293(m, b+1840, b+128, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
j:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ar
	as = 4686336260883611648
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	Fn9233(m, b+1824, b+96, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	at = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = at
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	av = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	df = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	Fn9118(m, b+1328, b+64, b+48, b+32, b+16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	Fn10015(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 3904
	return
k:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = am
	an = 4681376913686528000
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = an
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
	bg = Fn10130(m, b+848, b+832)
	a = m.M
	if bg == 0 {
		goto c
	}
	G = d + l1
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	du = *(*float64)(unsafe.Add(a, uint32(G)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c0
	Fn10157(m, b+1808, b+816, 178504, 2897376)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c2
	Fn9881(m, b+1792, b+800, b+784)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bj == 0 {
		goto l
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c6
	Fn10004(m, l0, b+768, b+752)
	a = m.M
	goto b
m:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto b
n:
	if y == 98 {
		goto k
	}
	goto c
o:
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ag
	ah = 4681375814174900224
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ah
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ba = Fn10130(m, b+320, b+304)
	a = m.M
	if ba == 0 {
		goto c
	}
	j = d + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	ds = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	Fn10157(m, b+1808, b+288, 183464, 2897232)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cI
	dt = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = dt
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aj
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	Fn10157(m, b+1760, b+272, 183536, 2897304)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = t
	ak = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	Fn9870(m, b+1744, b+256, b+240, b+224)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cP
	Fn9870(m, b+1728, b+208, b+192, b+176)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf == 0 {
		goto p
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cT
	Fn10004(m, l0, b+160, b+144)
	a = m.M
	goto b
q:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aa
	ab = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ab
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	a4 = Fn10130(m, b+736, b+720)
	a = m.M
	if a4 == 0 {
		goto c
	}
	i = d + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	dq = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	co = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	Fn10157(m, b+1808, b+704, 183464, 2897088)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cq
	dr = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = dr
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ad
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cr
	Fn10157(m, b+1760, b+688, 183536, 2897160)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = r
	ae = 4676843077489393664
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ct
	Fn9870(m, b+1744, b+672, b+656, b+640)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cx
	Fn9870(m, b+1728, b+624, b+608, b+592)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 0 {
		goto r
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	Fn10004(m, l0, b+576, b+560)
	a = m.M
	goto b
s:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	goto b
t:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	goto b
u:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto b
v:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = X
	Y = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Y
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	a0 = Fn10130(m, b+544, b+528)
	a = m.M
	if a0 == 0 {
		goto c
	}
	F = d + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	dp = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b7
	Fn10157(m, b+1808, b+512, 186504, 2896728)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	Fn9881(m, b+1792, b+496, b+480)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto w
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cd
	Fn10004(m, l0, b+464, b+448)
	a = m.M
	goto b
x:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = U
	V = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = V
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	aW = Fn10130(m, b+432, b+416)
	a = m.M
	if aW == 0 {
		goto o
	}
	E = d + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	do = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	Fn10157(m, b+1808, b+400, 188752, 2896656)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	Fn9881(m, b+1792, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto m
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b4
	Fn10004(m, l0, b+352, b+336)
	a = m.M
	goto b
h:
	if g != 195 {
		goto y
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	D = aO
z:
	if D != 102 {
		goto c
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = O
	P = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = P
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = O
	aQ = Fn10130(m, b+1264, b+1248)
	a = m.M
	if aQ == 0 {
		goto c
	}
	h = d + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	dm = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Q
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bI
	Fn10157(m, b+1808, b+1232, 183464, 2896944)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bK
	dn = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = dn
	R = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = R
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bL
	Fn10157(m, b+1760, b+1216, 183536, 2897016)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = n
	S = 4683902491895529472
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = T
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bN
	Fn9870(m, b+1744, b+1200, b+1184, b+1168)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = o
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bR
	Fn9870(m, b+1728, b+1152, b+1136, b+1120)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bV
	Fn10004(m, l0, b+1104, b+1088)
	a = m.M
	goto b
g:
	if g != 195 {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	B = aI
B:
	if B != 98 {
		goto c
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = K
	L = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = L
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	aK = Fn10130(m, b+1072, b+1056)
	a = m.M
	if aK == 0 {
		goto c
	}
	C = d + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	dl = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bz
	Fn10157(m, b+1808, b+1040, 179416, 2896872)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bB
	Fn9881(m, b+1792, b+1024, b+1008)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto t
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	Fn10004(m, l0, b+992, b+976)
	a = m.M
	goto b
i:
	if g != 195 {
		goto C
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	z = aC
D:
	if z != 117 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = H
	I = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = I
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = H
	aE = Fn10130(m, b+960, b+944)
	a = m.M
	if aE == 0 {
		goto c
	}
	A = d + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	dk = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bq
	Fn10157(m, b+1808, b+928, 196176, 2896800)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	br = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bs
	Fn9881(m, b+1792, b+912, b+896)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bw
	Fn10004(m, l0, b+880, b+864)
	a = m.M
	goto b
f:
	if g != 195 {
		goto E
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	x = aA
F:
	y = x & 65535
	switch y + -110 {
	case 0:
		goto v
	case 1:
		goto q
	case 2, 3, 4:
		goto c
	case 5:
		goto x
	default:
		goto n
	}
E:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	x = aB
	goto F
C:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	z = aD
	goto D
A:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	B = aJ
	goto B
y:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	D = aP
	goto z
w:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto b
r:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	goto b
p:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
	goto b
l:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto b
d:
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dc
	goto j
}
func Fn8019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, b, aL, aM, J, d, k, aN, l, u, aO, K, L, N, aP, aQ int32
	var aR, aS, O, aT, aU, aV, aW, aX, P, v, aY, aZ, a0, a1, a2, Q int32
	var n, a3, R, h, S, w, a4, a5, a6, T, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, U, o, bg, p, x, bh, V, W, X, bi, bj, bk, bl int32
	var bm, Y, y, z, A, B, q, j, bn, bo, bp, bq, br, bs, bt, Z int32
	var C, bu, bv, bw, bx, by int32
	var c, bz, bA, bB, bC, D, bD, bE, bF, aa, bG, ab, bH, bI, ac, ad int64
	var ae, bJ, bK, bL, bM, bN, bO, af, bP, bQ, bR, bS, bT, ag, ah, bU int64
	var bV, ai, aj, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ak int64
	var b8, b9, al, am, i, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, an, ao, cs, ap, ct, cu, cv, cw, cx int64
	var aq, ar, as, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, E, F, cO, cP, cQ, cR, at, au, av, aw, r, ax, cS int64
	var cT, cU, cV, cW, G, ay, cX, cY, H, s, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, t, az, db, dc, dd, de, df, dg, dh, aA int64
	var aB, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, aC int64
	var du, dv, dw, dx, I, dy, dz, aD, aE, f, aF, aG, g, dA, e, dB float64
	var dC, dD, dE, dF, dG, aH, aI, aJ float64
	_ = a3
	aK = m.G0
	b = aK - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+1168)) < 131073 {
		goto i
	}
	Fn8678(m, b+1168)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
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
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	du = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto v
	}
	k = J
w:
	if k == 0 {
		l = J
		goto x
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aN
x:
	if l == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[51])))
	if int32(uint32(u)>>16) != l {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	K = d + aO
	L = u & 65535
	N = L << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bA
	dv = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dv
y:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = D
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bD
	if D == 0 {
		goto k
	}
	if D != 7 {
		goto z
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(dw) == 0 {
		goto k
	}
z:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	Fn10157(m, b+1120, b+848, 262456, 2990616)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bG
	ab = aa & 4294967295
	if ab != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aR = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dx))))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aR)
B:
	I = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if ac != 1 {
		goto C
	}
	if base.F64_ne(I, float64(0)) != 0 {
		aD = I
		goto l
	}
b:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 3216
	return
a:
	return
v:
	k = base.I32_trunc_sat_f64_u(du)
	goto w
j:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bC
	Fn9162(m, b+992, b+864, 245536, 2990544)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto y
D:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if aB != 1 {
		goto E
	}
	if aA != 1 {
		goto b
	}
	if base.F64_eq(aI, aJ) != 0 {
		goto d
	}
	goto b
k:
	Fn10017(m, 42, 96968)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	Fn9872(m, b+1152, b+832)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto B
n:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = af
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	Fn9878(m, b+1104, b+768, b+752)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	Fn10157(m, b+992, b+736, 128016, 2990688)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ag
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	Fn10157(m, b+1088, b+720, 128040, 2990760)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if aj != 1 {
		goto F
	}
	if ai != 1 {
		g = f
		goto c
	}
	if base.F64_eq(aF, aG) != 0 {
		goto e
	}
	g = f
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto o
	}
	if ak != 7 {
		goto G
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dA) == 0 {
		goto o
	}
G:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b9
	Fn10157(m, b+992, b+608, 128016, 2990904)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = al
	if base.F64_ge(g, float64(0)) == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	n = base.I32_wrap_i64(ab)
	a3 = base.B2i32(n != 72)
	e = g
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = e
	if n != 72 {
		goto I
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(e)
J:
	if 2147483646 < uint32(h) {
		goto q
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto q
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	S = base.I32_trunc_sat_f64_u(dB)
	w = d + S
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a4) <= uint32(h) {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a5) <= uint32(h) {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+a6+h<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ao
	cs = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cs
	if base.I32_wrap_i64(ao) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(S)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ct
	Fn9424(m, b+992, b+496, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cv
L:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cx
h:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	Fn10157(m, b+992, b+480, 128040, 2990976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = as
	cy = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cy
	if as != 1 {
		goto r
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if cz != 1 {
		goto r
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(dC, dD) != 0 {
		goto s
	}
	goto m
l:
	aE = base.F64_add(aD, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aE
	f = aE
	goto n
C:
	O = base.I32_wrap_i64(ac)
	switch O + -1 {
	case 0:
		goto M
	default:
	case 3:
		goto t
	}
N:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bO
	Fn9067(m, b+992, b+784)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aD = dz
	goto l
t:
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ae
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	Fn9070(m, b+992, 1, b+816, b+800)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bM
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	f = dy
	goto n
M:
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto b
	}
	if O != 4 {
		goto N
	}
	goto t
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if a0 == 0 {
		goto O
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	Fn9166(m, b+1072, b+640, 262472, b+624, 2990832, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = base.F64_add(f, float64(-1))
	goto c
F:
	P = base.I32_wrap_i64(ai)
	v = base.I32_wrap_i64(aj)
	if v&-129 != 67 {
		goto P
	}
	if P&-129 == 67 {
		goto Q
	}
P:
	if v != P {
		g = f
		goto c
	}
	if v != 4 {
		goto R
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	aY = Fn10146(m, b+704, b+688)
	a = m.M
	if aY == 0 {
		goto e
	}
	g = f
	goto c
Q:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	aZ = Fn10130(m, b+672, b+656)
	a = m.M
	if aZ == 0 {
		g = f
		goto c
	}
	goto e
R:
	if base.I32_trunc_sat_f64_u(aF) == base.I32_trunc_sat_f64_u(aG) {
		goto e
	}
	g = f
	goto c
o:
	Fn10017(m, 42, 96968)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = an
	goto g
I:
	if n&-129 != 67 {
		goto T
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	Fn9060(m, b+992, b+560, b+544)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cl
	goto h
p:
	if base.F64_gt(e, float64(0)) != 0 {
		goto U
	}
	R = 0
V:
	h = R
	goto J
U:
	R = -1
	goto V
q:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	Fn9878(m, b+992, b+528, b+512)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cf
	goto h
K:
	if i&4398046511104 != 0 {
		T = b + 992
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
T:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	Fn9878(m, b+992, b+592, b+576)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cr
	goto h
s:
	be = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if be == 0 {
		goto S
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cH
	Fn9166(m, b+992, b+336, 262488, b+320, 2991048, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cJ
	U = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l1)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cK == 7 {
		goto W
	}
	o = U
X:
	if o == 0 {
		p = U
		goto Y
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bg
Y:
	if p == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+2991120+p<<2&28)))
	if int32(uint32(x)>>16) != p {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	V = d + bh
	W = x & 65535
	X = W << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cL
	dF = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dF
Z:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cR
	Fn9870(m, b+992, b+288, b+272, b+256)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if n != 72 {
		goto aa
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bk = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dG))+12))
	if bk == 0 {
		goto ab
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn10157(m, b+992, b+160, 262536, 2991192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = e
	av = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aw
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = r
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9876(m, b+992, b+144, b+128, b+112, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cW
ac:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c8
ad:
	aH = base.F64_add(e, float64(-1))
	if base.F64_ge(aH, float64(0)) != 0 {
		e = aH
		goto H
	}
	goto b
r:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cD
	bc = Fn10149(m, b+464, b+448)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 1 {
		goto m
	}
	goto s
W:
	o = base.I32_trunc_sat_f64_u(dE)
	goto X
u:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cN
	Fn9162(m, b+992, b+304, 262512, 2991120)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto Z
aa:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = da
	Fn10157(m, b+1024, b+240, 262536, 6198648)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	db = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = df
	Fn9876(m, b+992, b+224, b+208, b+192, b+176)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dh
	goto ad
ab:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = e
	Y = 72
	y = Fn10049(m, Q, Y)
	a = m.M
	z = d + y
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = ay
	A = 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y + A
	B = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	q = Fn10049(m, Q, Y)
	a = m.M
	j = d + q
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q + A
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
	Fn10109(m, q, B, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	H = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(y)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = c4
	Fn8740(m, b+992, b+64, b+48, b+32, b+A, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c6
	goto ac
d:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if bw == 0 {
		goto D
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dt
	Fn9166(m, b+992, b+368, 262552, b+352, 2991264, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
E:
	Z = base.I32_wrap_i64(aA)
	C = base.I32_wrap_i64(aB)
	if C&-129 != 67 {
		goto ae
	}
	if Z&-129 == 67 {
		goto af
	}
ae:
	if C != Z {
		goto b
	}
	if C != 4 {
		goto ag
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dl
	bu = Fn10146(m, b+432, b+416)
	a = m.M
	if bu == 0 {
		goto d
	}
	goto b
af:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dp
	bv = Fn10130(m, b+400, b+384)
	a = m.M
	if bv == 0 {
		goto b
	}
	goto d
ag:
	if base.I32_trunc_sat_f64_u(aI) == base.I32_trunc_sat_f64_u(aJ) {
		goto d
	}
	goto b
	goto b
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, al, am, an, i, r, ao, s, d, ap int32
	var t, aq, ar, as, at, j, u, v, w, f, au, x, av, aw, k, g int32
	var ax, ay, y, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, z, e, A, aQ, aR, aS, aT, aU, aV, n, o, B int32
	var aW, aX, aY, C, q, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb int32
	var c, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, D, bu, bv, bw, bx, by, E, bz, bA, bB, bC, bD, bE int64
	var F, bF, bG, bH, bI, G, bJ, bK, H, I, bL, bM, l, J, p, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, K, L, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, N, cl, cm, cn, O, co, cp, cq, cr, cs, ct, P, Q int64
	var h, R, S, T, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, U, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, V, W, X, Y, Z, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var aa int64
	var dm, dn, do, dp, dq, dr, ds, dt, ab, du, dv, dw, dx, dy, dz, dA float64
	var dB, ac, ad, ae, dC, dD float64
	af = m.G0
	b = af - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+1312)) < 131073 {
		goto c
	}
	Fn8678(m, b+1312)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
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
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bd
	Fn10157(m, b+1296, b+944, 139696, 5159112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bf
	aj = Fn10129(m, b+928, 678320, 10)
	a = m.M
	if aj == 0 {
		goto i
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bh
	Fn10157(m, b+1264, b+912, 678352, 5159184)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bk
	Fn10157(m, b+1104, b+896, 678336, 5159256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bn
	Fn10157(m, b+1248, b+880, 268120, 5159328)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = br
	Fn10157(m, b+1216, b+864, 678376, 5159400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = i + l1
	do = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	s = 6
	Fn9120(m, b+1200, s)
	a = m.M
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	d = i + base.I32_trunc_sat_f64_u(dq)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = dm
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688349878990929920
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = dn
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bl)
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = dr
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = dp
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = do
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	if t != 0 {
		goto j
	}
	aq = Fn10115(m, 678808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aq)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	Fn9394(m, b+1104, b+848, 2435352, b+832)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = b + 1200
	g = i
b:
	bI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bI
	G = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = G
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bK
	Fn10157(m, b+1104, b+752, 633880, 5159616)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = H
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bM
	Fn10157(m, b+1104, b+736, 678264, 5159688)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = J
	if l == 0 {
		goto d
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	y = base.I32_trunc_sat_f64_u(dw)
	if l != 7 {
		goto k
	}
	if y == 0 {
		goto d
	}
k:
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if p != 9 {
		goto l
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	Fn8799(m, b+1104, b+704)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bQ
m:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bW
	Fn10157(m, b+1104, b+688, 139696, 5159832)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if p != 9 {
		goto n
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b0
	Fn8799(m, b+1104, b+656)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b2
o:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	Fn10157(m, b+1232, b+640, 622176, 5159976)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	Fn10157(m, b+1104, b+624, 678728, 5160048)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = L
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	Fn9874(m, b+1104, b+608, b+592, b+576)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	Fn10157(m, b+1104, b+560, 678712, 5160120)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ck
	Fn10157(m, b+1104, b+544, 678264, 5160192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = N
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cl
	if base.I32_wrap_i64(N) != 72 {
		goto p
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aJ = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(dB))))
	ad = base.F64_convert_i32_u(aJ)
q:
	if base.F64_eq(ad, float64(0)) != 0 {
		goto e
	}
f:
	P = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = P
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	Fn8869(m, b+1104, b+512, b+496, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
r:
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ae
	z = 6
	Fn9120(m, b+1152, z)
	a = m.M
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	e = g + base.I32_trunc_sat_f64_u(dC)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dy
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = dx
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dz
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = dA
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ae
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = dv
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	if A != 0 {
		goto s
	}
	aQ = Fn10115(m, 678928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aQ)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	Fn9394(m, b+1104, b+416, 2435496, b+400)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
t:
	if base.I32_wrap_i64(l) != 72 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+y)+12))
	if aS == 0 {
		goto v
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cy
	Fn10157(m, b+1136, b+320, 111680, 5160408)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cE
	Fn9870(m, b+1104, b+304, b+288, b+272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cT
	C = 0
	q = Fn10106(m, C, 2)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	Fn10109(m, q, C, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+q))) = 1
	V = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = V
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(q)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	Fn8869(m, b+1104, b+192, b+176, b+160)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cY
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if a0 == 0 {
		goto w
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c2
	Fn9166(m, b+1104, b+144, 678712, b+128, 5160480, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c6
	Fn10157(m, b+1280, b+112, 139696, 5160552)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	a3 = Fn10129(m, b+96, 678320, 10)
	a = m.M
	if a3 == 0 {
		goto x
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	Fn10157(m, b+1104, b+80, 678336, 5160624)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dd
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dD
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if a6 == 0 {
		goto y
	}
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	Fn9166(m, b+1104, b+48, 633880, b+32, 5160768, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if p == 0 {
		goto z
	}
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dl
	Fn9166(m, b+1104, b+16, 678728, b, 5160840, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		aa = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
		m.G0 = b + 3360
		return
	}
a:
	return
i:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = by
	Fn10157(m, b+1104, b+816, 678352, 5159472)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = E
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bz
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bB
	Fn10157(m, b+1104, b+800, 678376, 5159544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l1)
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	u = j + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[53]))))
	ab = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = base.I64_extend_i32_u(v) & 255
	w = 5
	Fn9120(m, b+1104, w)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bE
	du = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	f = j + base.I32_trunc_sat_f64_u(du)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bC)
	au = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693384474015039488
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4686656218767294464
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ds
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = dt
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = ab
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	if x != 0 {
		goto A
	}
	av = Fn10115(m, 678872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(av)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	Fn9394(m, b+1104, b+784, 2435424, b+768)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = b + 1216
	g = j
	goto b
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	k = b + 1200
	g = i
	goto b
A:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	k = b + 1216
	g = j
	goto b
d:
	Fn10017(m, 42, 97192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	Fn10157(m, b+1104, b+720, 46288, 5159760)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bU
	goto m
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b4
	Fn10157(m, b+1104, b+672, 46288, 5159904)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b6
	goto o
e:
	if p != 9 {
		goto B
	}
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	Fn8799(m, b+1168, b+448)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
C:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	Fn10157(m, b+1104, b+432, 623648, 5160336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto r
D:
	if base.I32_wrap_i64(O) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto f
	}
	goto e
p:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	Fn9872(m, b+1104, b+528)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if O != 1 {
		goto D
	}
	ad = ac
	goto q
B:
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cr
	Fn10157(m, b+1168, b+464, 46288, 5160264)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto C
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(A)
	goto t
u:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	Fn10157(m, b+1120, b+384, 111680, 6280944)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cR
	Fn9870(m, b+1104, b+368, b+352, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto g
v:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	n = Fn10049(m, aV, 72)
	a = m.M
	o = g + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	Fn10109(m, n, B, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(n)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	Fn9301(m, b+1104, b+240, b+224)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto g
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	Fn10157(m, b+1104, b+64, 678352, 5160696)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, o, l, p, r, aA, d, t, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, u, f, aL, aM, v, aN, aO, aP, aQ int32
	var aR, w, h, x, y, aS, aT, aU, aV, aW, aX, k, i, aY, aZ, a0 int32
	var q, s, a1, e, z, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, A int32
	var g, bc, bd, B, be, bf, bg, bh, bi, C, j, D, E, bj, bk, bl int32
	var bm, F, n, bn, G, bo, bp, bq, br int32
	var c, bs, bt, H, bu, bv, I, bw, bx, by, bz, bA, J, bB, bC, bD int64
	var bE, bF, bG, bH, bI, K, L, bJ, bK, N, O, bL, bM, P, bN, bO int64
	var bP, bQ, bR, bS, Q, R, S, bT, T, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, U, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, V, cm, W, X, cn, co, cp, cq, Y, cr int64
	var cs, Z, ct, cu, cv, cw, cx, aa, cy, cz, cA, cB, cC, cD, cE, cF int64
	var ab, ac, cG, cH, ad, ae, cI, cJ, af, cK, cL, cM, cN, cO, cP, ag int64
	var ah, ai, cQ, aj, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, ak int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, al, dk, dl, dm, dn, do int64
	var am, an, dp, dq, ao, ap, dr, ds, dt, du, dv, dw, aq, ar, as, dx float64
	var dy, at, au, dz, dA, dB, dC, dD, dE, dF float64
	av = m.G0
	b = av - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+1552)) < 131073 {
		goto d
	}
	Fn8678(m, b+1552)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	c = 0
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
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bt
	Fn8210(m, b+3600, l1, b+960)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(H+-1) {
		goto m
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	i = k + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[57]))))
	dw = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = dw
	aq = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = V
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	Fn10157(m, b+1488, b+512, 217808, 4640928)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cq
	Fn9870(m, b+1096, b+496, b+480, b+464)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	if 1 < uint64(Y+-1) {
		goto n
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+1096))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		goto b
	}
g:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = di
	F = 2
	Fn9120(m, b+1504, F)
	a = m.M
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	n = k + base.I32_trunc_sat_f64_u(dE)
	bn = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bn)
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4691816089397493760
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dF
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	if G != 0 {
		goto o
	}
	bo = Fn10115(m, 621352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bo)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	Fn9394(m, b+3600, b+32, 2377608, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	Fn5611(m, l0, l1, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
q:
	m.G0 = b + 3616
	return
a:
	return
c:
	Fn10017(m, 42, 243456)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	l = o + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1120)))
	dp = *(*float64)(unsafe.Add(a, uint32(l)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = I
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bw
	p = b + 1200
	r = b + 928
	aA = m.G0
	d = aA - 48
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if t == 6 {
		goto r
	}
	if t != 33 {
		goto s
	}
	bx = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	Fn8721(m, d+32, d+16)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bA
	Fn8779(m, p, d)
	a = m.M
h:
	m.G0 = d + 48
	J = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(J+-1) {
		goto t
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243456)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if H == 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bv
	az = Fn10003(m, b+944)
	a = m.M
	if az == 0 {
		goto f
	}
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*float64)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(dq))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[60]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(aD)>>4) & 1)
	goto h
s:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto h
i:
	Fn9120(m, b+1488, 4)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bE
	Fn10157(m, b+1472, b+896, 376, 4640568)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	Fn9306(m, b+3600, b+880, b+864)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = -2251799813685248
	K = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	Fn9895(m, b+1536, b+848, b+832, b+816, 0, b+1192)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	Fn10157(m, b+1504, b+800, 593312, 4640640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(l1)
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	dr = *(*float64)(unsafe.Add(a, uint32(l)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dr
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = P
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bN
	Fn10157(m, b+1440, b+784, 465008, 4640712)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO&4294967167 != 67 {
		goto u
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bQ
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 4681425292198150144
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 4693581424035364864
	Fn10143(m, b+1392, 3, b+1144)
	a = m.M
	u = 4
	Fn9120(m, b+1376, u)
	a = m.M
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	f = o + base.I32_trunc_sat_f64_u(ds)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693581011718504448
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693351213788299264
	aL = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aL)
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dt
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bT)
	aM = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	if v != 0 {
		goto w
	}
	aN = Fn10115(m, 621064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1128)) = base.F64_convert_i32_u(aN)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	Fn9394(m, b+3600, b+752, 2377320, b+736)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
x:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b2
	Fn9870(m, b+1360, b+720, b+704, b+688)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	Fn10157(m, b+1344, b+672, 593496, 4640784)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[53]))))
	w = 3
	Fn9120(m, b+1280, w)
	a = m.M
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	h = o + base.I32_trunc_sat_f64_u(dv)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(aR)
	x = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = du
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4693582523546992640
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(w)
	y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	if y != 0 {
		goto y
	}
	aS = Fn10115(m, 621136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = base.F64_convert_i32_u(aS)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b7
	Fn9394(m, b+3600, b+656, 2377392, b+640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
z:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cd
	Fn9870(m, b+1264, b+624, b+608, b+592)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	Fn9870(m, b+3600, b+576, b+560, b+544)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	Fn5612(m, l0, l1, b+528)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto q
t:
	if J == 0 {
		goto j
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bC
	aE = Fn10003(m, b+912)
	a = m.M
	if aE == 0 {
		goto j
	}
	goto i
u:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bS
	Fn9072(m, b+3600, b+768)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(y)
	goto z
b:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1120)))
	dx = *(*float64)(unsafe.Add(a, uint32(i)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	q = b + 1080
	s = b + 432
	a1 = m.G0
	e = a1 - 48
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if z == 6 {
		goto A
	}
	if z != 33 {
		goto B
	}
	cu = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cv
	Fn8721(m, e+32, e+16)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cx
	Fn8779(m, q, e)
	a = m.M
k:
	m.G0 = e + 48
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	if 1 < uint64(aa+-1) {
		goto C
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1080))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto l
	}
	goto c
n:
	if Y == 0 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cs
	a0 = Fn10003(m, b+448)
	a = m.M
	if a0 != 0 {
		goto g
	}
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	dy = *(*float64)(unsafe.Add(a, uint32(s)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(dy))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[60]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(a4)>>4) & 1)
	goto k
B:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto k
l:
	Fn9120(m, b+1424, 4)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	Fn10157(m, b+1408, b+400, 376, 4641000)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	Fn9306(m, b+3600, b+384, b+368)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = -2251799813685248
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	Fn9895(m, b+1248, b+352, b+336, b+320, 0, b+1072)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	Fn10157(m, b+1440, b+304, 593312, 4641072)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aq
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cJ
	af = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1104)))
	dz = *(*float64)(unsafe.Add(a, uint32(i)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = af
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cK
	Fn10157(m, b+1376, b+288, 465008, 4641144)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL&4294967167 != 67 {
		goto D
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = cN
E:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4681425292198150144
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = 4693583416900190208
	Fn10143(m, b+1328, 3, b+1024)
	a = m.M
	A = 4
	Fn9120(m, b+1312, A)
	a = m.M
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	g = k + base.I32_trunc_sat_f64_u(dA)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4693583073302806528
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693351213788299264
	bc = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bc)
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dB
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cQ)
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	if B != 0 {
		goto F
	}
	be = Fn10115(m, 621264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(be)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cT
	Fn9394(m, b+3600, b+256, 2377464, b+240)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
G:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cZ
	Fn9870(m, b+1296, b+224, b+208, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c1
	Fn10157(m, b+1280, b+176, 593496, 4641216)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[53]))))
	C = 3
	Fn9120(m, b+1232, C)
	a = m.M
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	j = k + base.I32_trunc_sat_f64_u(dD)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(bi)
	D = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = dC
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4693582523546992640
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(C)
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	if E != 0 {
		goto H
	}
	bj = Fn10115(m, 621312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bj)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c4
	Fn9394(m, b+3600, b+160, 2377536, b+144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
I:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	Fn9870(m, b+1216, b+128, b+112, b+96)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	Fn9870(m, b+3600, b+80, b+64, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
C:
	if aa == 0 {
		goto c
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	a5 = Fn10003(m, b+416)
	a = m.M
	if a5 == 0 {
		goto c
	}
	goto l
D:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cP
	Fn9072(m, b+3600, b+272)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(E)
	goto I
o:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(G)
	goto p
}
