package p168

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p167"
	"unsafe"
)

func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a2, a, a3, a4, f, s, e, d, t, u, a5, a6, v, w, a7, a8 int32
	var a9, ba, bb, bc, bd, x, p, be, y, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, z, br, A, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, B, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, C int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var c, D, E, bX, F, G, bY, bZ, b0, b1, b2, b3, b4, b5, b6, H int64
	var I, h, b7, b8, J, K, L, N, O, b9, ca, P, cb, cc, cd, ce int64
	var cf, cg, ch, ci, Q, R, i, cj, S, T, U, V, ck, cl, cm, cn int64
	var j, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, W, cy, cz, X, Y int64
	var q, r, cA, cB, cC, cD, cE, cF, Z, aa, ab, ac, cG, cH, cI, cJ int64
	var k, cK, cL, cM, cN, cO, cP, cQ, cR, l, cS, ad, ae, af, ag, cT int64
	var cU, cV, cW, n, cX, cY, cZ, c0, c1, c2, c3, c4, ah, c5, c6, ai int64
	var aj, ak, al, c7, c8, c9, da, am, an, ao, ap, db, dc, dd, de, df int64
	var dg, o, dh, di, dj, dk, dl, dm, aq, ar, as, at, au, av, dn, do int64
	var dp, dq, aw, ax, dr, ds, dt, du, dv, dw, dx, dy, ay, dz, dA, az int64
	var aA, aB, aC, aD, aE, dB, dC, dD, dE, aF, aG, aH, aI, dF, dG, dH int64
	var dI, dJ, dK, aJ, aK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var aL, aM, aN, aO, aP, aQ, aR, g, aS, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, aT, aU, d6, d7, d8, d9, aV int64
	var ea, eb, ec, ed, ee, ef, aW, aX, eg, aY, aZ, eh, a0, a1 float64
	a2 = m.G0
	a = a2 - 4000
	m.G0 = a
	if 33030144 <= uint32(a+1952) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(a3-(a+1952)) < 131073 {
		goto e
	}
	Fn8678(m, a+1952)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	s = 3
	e = Fn10114(m, l1, s)
	b = m.M
	d = f + e
	ea = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = ea
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(d)+48)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < uint32(s) {
		goto q
	}
	Fn10056(m, e)
	b = m.M
q:
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 37
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(t)
	u = f + t
	E = int64(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[1]))))
	eb = *(*float64)(unsafe.Add(b, uint32(u)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = E
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bX
	Fn10157(m, a+1904, a+1328, 127168, 5615880)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = F
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b3
	Fn9876(m, a+1680, a+1312, a+1296, a+1280, a+1264)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 37
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(v)
	w = f + v
	b4 = int64(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[4]))))
	ec = *(*float64)(unsafe.Add(b, uint32(w)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = b6
	Fn10157(m, a+1680, a+1248, 677592, 5615952)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = I
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = h
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = H
	Fn9870(m, a+1872, a+1232, a+1216, a+1200)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ed = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = ed
	J = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*uint8)(unsafe.Add(b, uint32(d)+32)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto r
	}
	Fn10056(m, e)
	b = m.M
r:
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = K
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = L
	N = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = N
	O = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = N
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ca
	Fn8869(m, a+1856, a+1184, a+1168, a+1152)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	*(*float64)(unsafe.Add(b, uint32(d)+8)) = ee
	P = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto s
	}
	Fn10056(m, e)
	b = m.M
s:
	cb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cc
	Fn10157(m, a+1936, a+1136, 721928, 5616024)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(b, uint32(a)+1944))
	if bb == 0 {
		goto t
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cg
	Fn9166(m, a+1920, a+1120, 473728, a+1104, 5616096, 1)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ci
	Fn10157(m, a+1680, a+1088, 721928, 5616168)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = Q
	i = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = i
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = cj
	if i == 0 {
		goto f
	}
	ef = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	x = base.I32_trunc_sat_f64_u(ef)
	if i != 7 {
		goto u
	}
	if x == 0 {
		goto f
	}
u:
	p = *(*int32)(unsafe.Add(b, _consts[6]))
	be = Fn10113(m, p+6320, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(be)
	y = base.I32_wrap_i64(i)
	if y == 81 {
		goto v
	}
	if y != 72 {
		goto w
	}
	bf = *(*int32)(unsafe.Add(b, uint32(f+x)+12))
	if bf == 0 {
		goto x
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = S
	Fn10157(m, a+1792, a+928, 129848, 5616240)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = U
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cn
	Fn9870(m, a+1824, a+912, a+896, a+880)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
y:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cv
g:
	l = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = l
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cS
	if l == 0 {
		goto h
	}
	eg = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	z = base.I32_trunc_sat_f64_u(eg)
	if l != 7 {
		goto z
	}
	if z == 0 {
		goto h
	}
z:
	br = Fn10113(m, p+6321, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(br)
	A = base.I32_wrap_i64(l)
	if A == 81 {
		goto A
	}
	if A != 72 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(b, uint32(f+z)+12))
	if bs == 0 {
		goto C
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ad
	Fn10157(m, a+1744, a+608, 97256, 5616384)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = af
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cW
	Fn9870(m, a+1776, a+592, a+576, a+560)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
D:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c2
i:
	B = *(*int32)(unsafe.Add(b, uint32(a)+1800))
	if B == 81 {
		goto E
	}
	if B != 72 {
		goto F
	}
	eh = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	bD = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(eh))+12))
	if bD == 0 {
		goto G
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aq
	Fn10157(m, a+1728, a+304, 97264, 5616528)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = at
	au = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = as
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = do
	Fn9870(m, a+1680, a+288, a+272, a+256)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dq
H:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dw
j:
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if dR&4294967167 != 67 {
		goto I
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dT
J:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = 4694733849660227584
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = 4694635237211111424
	C = a + 1680
	Fn10143(m, C, 3, a+1392)
	b = m.M
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aP
	aQ = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aQ
	aR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aR
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = g
	aS = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	Fn9511(m, C, a+128, a+112, a+96, a+80)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dX
	bP = *(*int32)(unsafe.Add(b, uint32(a)+1928))
	if bP == 0 {
		goto K
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d1
	Fn9166(m, a+1680, a+64, 137896, a+48, 5616672, 1)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d5
	Fn10157(m, a+1680, a+32, 721928, 5616744)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aT
	bS = Fn10113(m, p+6322, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(bS)
	bT = *(*int32)(unsafe.Add(b, uint32(a)+1928))
	if bT == 0 {
		goto L
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a))) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d9
	Fn9166(m, a+1888, a+16, 244040, a, 5617104, 1)
	b = m.M
	bU = m.ExcPending
	if bU == 0 {
		aV = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aV
		*(*int64)(unsafe.Add(b, uint32(l0))) = aV
		m.G0 = a + 4000
		return
	}
a:
	return
k:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cR
	goto g
b:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = k
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = k
	Fn9052(m, a+1680, a+976, a+960, a+944)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cP
	goto k
f:
	Fn10017(m, 42, 97192)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Z
	Fn10157(m, a+1760, a+816, 129848, 6308736)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ab
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cJ
	Fn9870(m, a+1840, a+800, a+784, a+768)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto g
v:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cx
	Fn8778(m, a+1600, a+1072)
	b = m.M
	W = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(W+-1) {
		goto M
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto l
	}
	goto b
x:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = j
	co = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = j
	Fn8724(m, a+1680, a+864, a+848, a+832)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ct
	goto y
l:
	X = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = X
	Fn10157(m, a+1680, a+1040, 129848, 5616312)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = q
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cD
	Fn9870(m, a+1680, a+1024, a+1008, a+992)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cF
	goto k
M:
	if W == 0 {
		goto b
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cz
	bj = Fn10003(m, a+1056)
	b = m.M
	if bj == 0 {
		goto b
	}
	goto l
m:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dm
	goto i
c:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = o
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = o
	Fn9106(m, a+1776, a+656, a+640, a+624)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto m
h:
	Fn10017(m, 42, 97192)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	am = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = am
	Fn10157(m, a+1712, a+496, 97256, 6308808)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ao
	db = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = de
	Fn9870(m, a+1680, a+480, a+464, a+448)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dg
	goto i
A:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c4
	Fn8778(m, a+1552, a+752)
	b = m.M
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if 1 < uint64(ah+-1) {
		goto N
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto n
	}
	goto c
C:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = n
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = n
	Fn8733(m, a+1776, a+544, a+528, a+512)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto D
n:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ai
	Fn10157(m, a+1744, a+720, 97256, 5616456)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ak
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = da
	Fn9870(m, a+1776, a+704, a+688, a+672)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto m
N:
	if ah == 0 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c6
	bw = Fn10003(m, a+736)
	b = m.M
	if bw == 0 {
		goto c
	}
	goto n
o:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dQ
	goto j
d:
	aJ = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aK
	Fn9179(m, a+1680, a+336, a+320)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dO
	goto o
F:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aF
	Fn10157(m, a+1696, a+208, 97264, 6308880)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aH = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aI
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dI
	Fn9870(m, a+1680, a+192, a+176, a+160)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dK
	goto j
E:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dy
	Fn8778(m, a+1488, a+432)
	b = m.M
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(ay+-1) {
		goto O
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto p
	}
	goto d
G:
	aw = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ax
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ax
	Fn9192(m, a+1680, a+240, a+224)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = du
	goto H
p:
	az = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = az
	Fn10157(m, a+1728, a+400, 97264, 5616600)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aC
	aD = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aB
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dC
	Fn9870(m, a+1680, a+384, a+368, a+352)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dE
	goto o
O:
	if ay == 0 {
		goto d
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dA
	bH = Fn10003(m, a+416)
	b = m.M
	if bH == 0 {
		goto d
	}
	goto p
I:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dV
	Fn9072(m, a+1680, a+144)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto J
L:
	Fn10017(m, 42, 96824)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bp, b, bq, br, bs, bt, bu, Z, c, f, bv, g, A, bw, aa, ab int32
	var ac, bx, by, bz, bA, bB, ad, bC, ae, bD, bE, af, h, bF, i, B int32
	var bG, ag, ah, ai, bH, bI, C, aj, bJ, bK, bL, j, D, bM, ak, al int32
	var am, bN, bO, bP, bQ, bR, an, k, bS, l, E, bT, ao, ap, aq, bU int32
	var bV, bW, bX, bY, ar, bZ, as, e, b0, b1, at, n, b2, o, F, b3 int32
	var au, av, aw, b4, b5, ax, p, b6, q, G, b7, ay, az, aA, b8, b9 int32
	var ca, aB, cb, aC, cc, cd, ce, cf, aD, r, cg, s, H, ch, aE, aF int32
	var aG, ci, cj, ck, aH, t, cl, u, I, cm, aI, aJ, aK, cn, co, cp int32
	var aL, v, cq, w, J, cr, aM, aN, aO, cs, ct int32
	var d, aP, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, aQ, aR, cM, cN, cO, cP, aS, aT, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, aU, cY, cZ, c0, c1, c2, c3, c4, c5, c6, K, c7 int64
	var c8, c9, da, aV, db, dc, dd, de, df, dg, dh, di, aW, aX, dj, dk int64
	var aY, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aZ, a0, a1, a2 int64
	var dw, dx, L, dy, a3, dz, dA, dB, dC, dD, dE, dF, dG, N, a4, a5 int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, O, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, a6, a7, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, a8, x, a9, ba, bb, bc, bd, eg, eh, be int64
	var bf, ei, ej, ek, el, em, en, eo, ep, P, Q, R, S, bg, y, bh int64
	var eq, er, es, et, eu, ev, ew, ex, T, U, V, W, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, X, Y, bi, bj, eI, eJ, bk int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, bl, bm, eS, z, eT, eU, eV, eW float64
	var eX, eY, eZ, e0, e1, e2, bn, bo, e3, e4, e5, e6, e7, e8, e9, fa float64
	var fb, fc float64
	bp = m.G0
	b = bp - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bq-(b+1392)) < 131073 {
		goto e
	}
	Fn8678(m, b+1392)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
e:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == d {
		goto f
	}
	if aP != 7 {
		goto w
	}
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eK) == 0 {
		goto f
	}
w:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cv
	Fn10157(m, b+1360, b+1040, 222232, 4008624)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cz
	Fn10157(m, b+1328, b+1024, 222240, 4008696)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cD
	Fn10157(m, b+1296, b+1008, 45288, 4008768)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cH
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eL = *(*float64)(unsafe.Add(a, uint32(l1)))
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cI == 7 {
		goto x
	}
	f = Z
y:
	if f == 0 {
		g = Z
		goto z
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bv
z:
	if g == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(A)>>16) != g {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aa = c + bw
	ab = A & 65535
	ac = ab << 3
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cJ
	eM = *(*float64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = eM
A:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aQ
	Fn10157(m, b+1248, b+976, 442192, 4008912)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cP
	Fn9881(m, b+1232, b+960, b+944)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if base.I32_wrap_i64(aS) == 4 {
		goto B
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if aT&4294967295 != 4 {
		goto C
	}
B:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cT
	Fn9070(m, b+1216, 1, b+896, b+880)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aU
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if cY != aU {
		goto E
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.F64_gt(eP, float64(0)) != 0 {
		goto h
	}
b:
	eS = *(*float64)(unsafe.Add(a, uint32(l1)))
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if da == 7 {
		goto F
	}
	C = 0
G:
	aj = c + C
	z = float64(0)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = z
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aV
	db = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if db != aV {
		goto I
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.F64_lt(z, eT) != 0 {
		goto i
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aY
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if dl != aY {
		goto K
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.F64_gt(eV, float64(0)) == 0 {
		goto j
	}
	e = b + 1344
d:
	N = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	a4 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = 0
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = a5
	if N != a5 {
		goto L
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(e0, float64(0)) != 0 {
		goto k
	}
c:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	m.G0 = b + 3456
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	f = base.I32_trunc_sat_f64_u(eL)
	goto y
g:
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cL
	Fn9162(m, b+3440, b+992, 441472, 4008840)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto A
C:
	if aS == 1 {
		ad = b + 1280
		goto M
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cV
	Fn9067(m, b+3440, b+928)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ad = b + 3440
M:
	eN = *(*float64)(unsafe.Add(a, uint32(ad)))
	if aT == 1 {
		ae = b + 1232
		goto N
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cX
	Fn9067(m, b+1152, b+912)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = b + 1152
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	eO = *(*float64)(unsafe.Add(a, uint32(ae)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_sub(eN, eO)
	goto D
h:
	af = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c3 == 7 {
		goto O
	}
	h = af
P:
	if h == 0 {
		i = af
		goto Q
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bF
Q:
	if i == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[8])))
	if int32(uint32(B)>>16) != i {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ag = c + bG
	ah = B & 65535
	ai = ah << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c4
	eR = *(*float64)(unsafe.Add(a, uint32(ag+ai+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = eR
R:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = K
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c7
	if 1 < uint64(K+-1) {
		goto S
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto b
	}
	goto c
E:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	bD = Fn10149(m, b+864, b+848)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 1 {
		goto b
	}
	goto h
O:
	h = base.I32_trunc_sat_f64_u(eQ)
	goto P
l:
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c6
	Fn9162(m, b+3440, b+832, 444976, 4008984)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto R
S:
	if K == 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c9
	bI = Fn10003(m, b+816)
	a = m.M
	if bI != 0 {
		goto c
	}
	goto b
F:
	C = base.I32_trunc_sat_f64_u(eS)
	goto G
i:
	if C != 0 {
		goto T
	}
	j = 0
U:
	if j == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4009056+j<<2&28)))
	if int32(uint32(D)>>16) != j {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = c + bM
	al = D & 65535
	am = al << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dg
	eU = *(*float64)(unsafe.Add(a, uint32(ak+am+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = eU
V:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	Fn9881(m, b+3440, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	z = base.F64_add(z, float64(1))
	goto H
I:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = df
	bJ = Fn10149(m, b+800, b+784)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != -1 {
		goto J
	}
	goto i
T:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	j = bL
	goto U
m:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = di
	Fn9162(m, b+3440, b+32, 448552, 4009056)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto V
j:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dr
	an = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l1)))
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ds == 7 {
		goto W
	}
	k = an
X:
	if k == 0 {
		l = an
		goto Y
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bS
Y:
	if l == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[9])))
	if int32(uint32(E)>>16) != l {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ao = c + bT
	ap = E & 65535
	aq = ap << 3
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dt
	eX = *(*float64)(unsafe.Add(a, uint32(ao+aq+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = eX
Z:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	Fn10157(m, b+3440, b+720, 442168, 4009200)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dx
	Fn9881(m, b+3440, b+704, b+688)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = L
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dy
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if base.I32_wrap_i64(a3) == 4 {
		goto aa
	}
	if L&4294967295 != 4 {
		goto ab
	}
aa:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dC
	Fn9070(m, b+1184, 1, b+640, b+624)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = b + 1184
	goto d
K:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dp
	bQ = Fn10149(m, b+768, b+752)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 1 {
		goto j
	}
	e = b + 1344
	goto d
W:
	k = base.I32_trunc_sat_f64_u(eW)
	goto X
n:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dv
	Fn9162(m, b+3440, b+736, 441472, 4009128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto Z
ab:
	if a3 == 1 {
		ar = b + 1264
		goto ac
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dE
	Fn9067(m, b+3440, b+672)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ar = b + 3440
ac:
	eY = *(*float64)(unsafe.Add(a, uint32(ar)))
	if L == 1 {
		as = b + 1216
		goto ad
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	Fn9067(m, b+1152, b+656)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	as = b + 1152
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	eZ = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_sub(eY, eZ)
	e = b + 1184
	goto d
k:
	at = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dL == 7 {
		goto ae
	}
	n = at
af:
	if n == 0 {
		o = at
		goto ag
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b2
ag:
	if o == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[10])))
	if int32(uint32(F)>>16) != o {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	au = c + b3
	av = F & 65535
	aw = av << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dM
	e2 = *(*float64)(unsafe.Add(a, uint32(au+aw+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = e2
ah:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = O
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dP
	if 1 < uint64(O+-1) {
		goto ai
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto p
	}
q:
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = be
	bf = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	Fn8883(m, b+1264, b+336, b+320)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
aj:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = el
	aD = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if em == 7 {
		goto ak
	}
	r = aD
al:
	if r == 0 {
		s = aD
		goto am
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cg
am:
	if s == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[11])))
	if int32(uint32(H)>>16) != s {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aE = c + ch
	aF = H & 65535
	aG = aF << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = en
	e8 = *(*float64)(unsafe.Add(a, uint32(aE+aG+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = e8
an:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Fn10157(m, b+3440, b+288, 441920, 4009488)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bg
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = y
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bh
	Fn9933(m, b+3440, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aH = 0
	e9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eu == 7 {
		goto ao
	}
	t = aH
ap:
	if t == 0 {
		u = aH
		goto aq
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cl
aq:
	if u == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[12])))
	if int32(uint32(I)>>16) != u {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aI = c + cm
	aJ = I & 65535
	aK = aJ << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ev
	fa = *(*float64)(unsafe.Add(a, uint32(aI+aK+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = fa
ar:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	Fn10157(m, b+3440, b+176, 442144, 4009632)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	Fn9876(m, b+3440, b+160, b+144, b+128, b+112)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aL = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l1)))
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eE == 7 {
		goto as
	}
	v = aL
at:
	if v == 0 {
		w = aL
		goto au
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cq
au:
	if w == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[13])))
	if int32(uint32(J)>>16) != w {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aM = c + cr
	aN = J & 65535
	aO = aN << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = eF
	fc = *(*float64)(unsafe.Add(a, uint32(aM+aO+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = fc
u:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	bi = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9870(m, b+3440, b+80, b+64, b+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
L:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dK
	b0 = Fn10149(m, b+608, b+592)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 1 {
		goto c
	}
	goto k
ae:
	n = base.I32_trunc_sat_f64_u(e1)
	goto af
o:
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dO
	Fn9162(m, b+3440, b+576, 447872, 4009272)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto ah
p:
	ax = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dS == 7 {
		goto av
	}
	p = ax
aw:
	if p == 0 {
		q = ax
		goto ax
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b6
ax:
	if q == 0 {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[14])))
	if int32(uint32(G)>>16) != q {
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ay = c + b7
	az = G & 65535
	aA = az << 3
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dT
	e4 = *(*float64)(unsafe.Add(a, uint32(ay+aA+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = e4
ay:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dX
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if base.I32_wrap_i64(a6) == 4 {
		goto az
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if a7&4294967295 != 4 {
		goto aA
	}
az:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d1
	Fn9070(m, b+3440, 1, b+496, b+480)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d3
aB:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ed
	Fn9874(m, b+3440, b+464, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ef
	a8 = 4691496543830671360
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a8
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	a9 = 4691497643342299136
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	Fn9329(m, b+3440, b+416, b+400)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bb
	bc = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bd
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ba
	Fn9898(m, b+1264, b+384, b+368, b+352)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto aj
ai:
	if O == 0 {
		goto q
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dR
	b5 = Fn10003(m, b+560)
	a = m.M
	if b5 == 0 {
		goto q
	}
	goto p
av:
	p = base.I32_trunc_sat_f64_u(e3)
	goto aw
v:
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dV
	Fn9162(m, b+3440, b+544, 447872, 4009344)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ay
aA:
	if a6 == 1 {
		aB = b + 1312
		goto aC
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d5
	Fn9067(m, b+3440, b+528)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aB = b + 3440
aC:
	e5 = *(*float64)(unsafe.Add(a, uint32(aB)))
	if a7 == 1 {
		aC = b + 1200
		goto aD
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d7
	Fn9067(m, b+1152, b+512)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aC = b + 1152
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	e6 = *(*float64)(unsafe.Add(a, uint32(aC)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_sub(e5, e6)
	goto aB
ak:
	r = base.I32_trunc_sat_f64_u(e7)
	goto al
r:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ep
	Fn9162(m, b+3440, b+304, 441472, 4009416)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto an
ao:
	t = base.I32_trunc_sat_f64_u(e9)
	goto ap
s:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	Fn9162(m, b+3440, b+192, 441472, 4009560)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto ar
as:
	v = base.I32_trunc_sat_f64_u(fb)
	goto at
t:
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	Fn9162(m, b+3440, b+96, 444080, 4009704)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, a0, a1, a2, a3, a4, a5, C, a6, q, D, d, g, a7, E int32
	var a8, a9, ba, bb, F, h, bc, G, bd, be, H, l, bf, I, bg, bh int32
	var bi, J, e, bj, K, bk, bl, bm, bn, bo, bp, s, t, L, bq, br int32
	var bs, bt, bu, N, y, bv, n, O, bw, bx, P, by, z, bz, bA, bB int32
	var Q, bC, bD, bE, R, S, bF, bG, T, bH, U, i, bI, V, bJ, bK int32
	var bL, W, j, bM, X, bN, bO, bP, Y, k, bQ, Z, bR, bS, bT, aa int32
	var f, bU, ab, bV, bW, bX, bY, bZ, u, v, ac, ad, b0, b1, b2, b3 int32
	var b4 int32
	var c, b5, b6, b7, b8, b9, ca, cb, cc, ae, af, cd, ce, w, cf, cg int64
	var ch, ci, cj, ck, cl, ag, cm, cn, co, cp, cq, cr, cs, ct, cu, ah int64
	var ai, cv, cw, cx, cy, aj, cz, cA, cB, cC, cD, ak, al, cE, cF, am int64
	var cG, cH, cI, cJ, cK, an, cL, cM, cN, cO, cP, cQ, cR, ao, cS, cT int64
	var cU, cV, cW, ap, aq, ar, as, cX, cY, cZ, c0, c1, c2, A, at, au int64
	var av, c3, c4, aw, ax, o, c5, c6, p, ay, az, c7, c8, c9, da, db int64
	var dc, aA, B, dd, aB, de, aC, df, aD, aE, dg, dh, aF, aG, di, dj int64
	var aH, x, dk, dl, dm, dn, aI, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, aJ, dB, dC, dD, dE, dF, dG, aK, dH, dI, aL, dJ int64
	var dK, dL, aM, aN, dM, dN, dO, dP, dQ, dR, dS, aO, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, aP, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, r, em, aQ, en, eo, aR, aS, ep, eq, er, es, et, eu, ev, aT float64
	var aU, ew, ex, aV, ey, ez, aW, eA, aX, eB, eC, aY, eD, eE, eF, eG float64
	var eH float64
	aZ = m.G0
	b = aZ - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(a0-(b+1504)) < 131073 {
		goto h
	}
	Fn8678(m, b+1504)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b6
	Fn10157(m, b+1472, b+960, 183536, 5234712)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b8
	Fn10157(m, b+1456, b+944, 128032, 5234784)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cc
	Fn10157(m, b+1200, b+928, 621792, 5234856)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ce
	Fn2987(m, l0, l1, b+912, b+896)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = w
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cf
	if w == 0 {
		goto i
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	C = base.I32_trunc_sat_f64_u(el)
	if w != 7 {
		goto l
	}
	if C == 0 {
		goto i
	}
l:
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cj
	Fn10157(m, b+1440, b+880, 593160, 5234928)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	em = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1496)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	D = 5
	Fn9120(m, b+1424, D)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	g = d + base.I32_trunc_sat_f64_u(aQ)
	en = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = en
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cl)
	a7 = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(a7)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4693897258750443520
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = em
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = r
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if E != 0 {
		goto m
	}
	a8 = Fn10115(m, 685032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(a8)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ag
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = co
	Fn9394(m, b+1200, b+864, 2442696, b+848)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
n:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	Fn10157(m, b+1200, b+832, 183536, 5235000)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	Fn10157(m, b+1200, b+816, 593160, 5235072)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ah
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aR
	F = 5
	Fn9120(m, b+1392, F)
	a = m.M
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	h = d + base.I32_trunc_sat_f64_u(aS)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cs)
	bc = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bc)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4681760093488807936
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = eo
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4693863036451028992
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = aR
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = r
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if G != 0 {
		goto o
	}
	bd = Fn10115(m, 685088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bd)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cx
	Fn9394(m, b+1200, b+800, 2442768, b+784)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
p:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	H = 3
	Fn9120(m, b+1376, H)
	a = m.M
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	l = d + base.I32_trunc_sat_f64_u(ep)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(cy)
	bf = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693353069214171136
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = aS
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = r
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if I != 0 {
		goto q
	}
	bg = Fn10115(m, 685144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bg)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cB
	Fn9394(m, b+1200, b+768, 2442840, b+752)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
r:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cD
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	Fn3492(m, b+1200, l1, b+736)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	J = 5
	Fn9120(m, b+1344, J)
	a = m.M
	er = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	e = d + base.I32_trunc_sat_f64_u(er)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cp)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aQ
	es = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = es
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cE)
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = eq
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if K != 0 {
		goto s
	}
	bk = Fn10115(m, 685184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(bk)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cI
	Fn9394(m, b+1200, b+720, 2442912, b+704)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
t:
	if base.I32_wrap_i64(w) != 72 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+C)+12))
	if bm == 0 {
		goto v
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cK
	Fn10157(m, b+1200, b+624, 111680, 5235144)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = et
	an = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cP
	Fn9870(m, b+1328, b+608, b+592, b+576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c2
	Fn10157(m, b+1200, b+512, 430584, 5235216)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = A
	at = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = at
	av = A & 4294967295
	if av == 72 {
		goto w
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c4
	Fn9115(m, b+1200, b+496)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	Fn10116(m, b+480)
	a = m.M
w:
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	N = base.I32_trunc_sat_f64_u(eu)
	y = d + N
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	n = 0
x:
	if av != 72 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if O <= n {
		goto b
	}
	if uint32(O) <= uint32(n) {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bw) <= uint32(n) {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+bx+n<<3)))
	if o == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(o) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = o
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = B
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dd
	if base.I32_wrap_i64(B) != 0 {
		aD = B
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(N)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	de = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = de
	Fn9424(m, b+1200, b+416, n)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aC
	df = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = df
	aD = aC
A:
	aE = aD
	R = n + 1
	S = b + 1424
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aE
	ex = *(*float64)(unsafe.Add(a, uint32(S)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ex
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dh
	Fn10157(m, b+1200, b+400, 621792, 5235288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	di = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dj
	Fn2987(m, b+1200, l1, b+384, b+368)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = x
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dk
	if x == 0 {
		goto k
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	T = base.I32_trunc_sat_f64_u(ey)
	if x != 7 {
		goto C
	}
	if T == 0 {
		goto k
	}
C:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	Fn10157(m, b+1200, b+352, 593160, 5235360)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	U = 5
	Fn9120(m, b+1408, U)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	i = d + base.I32_trunc_sat_f64_u(aW)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aH)
	bI = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(bI)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4681760093488807936
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4693897258750443520
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = ez
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = r
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if V != 0 {
		goto D
	}
	bJ = Fn10115(m, 685240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(bJ)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	do = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	Fn9394(m, b+1200, b+336, 2442984, b+320)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
E:
	dr = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dv
	Fn10157(m, b+1200, b+304, 593160, 5235432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	W = 5
	Fn9120(m, b+1360, W)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	j = d + base.I32_trunc_sat_f64_u(aX)
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = eB
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4681760093488807936
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dz)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4693863036451028992
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = eA
	bM = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(bM)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(dy)
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = eC
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(dA)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if X != 0 {
		goto F
	}
	bN = Fn10115(m, 685296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bN)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dD
	Fn9394(m, b+1200, b+288, 2443056, b+272)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
G:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	Fn10157(m, b+1200, b+256, 111688, 5235504)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aK
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aY
	Y = 4
	Fn9120(m, b+1200, Y)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dI
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	k = d + base.I32_trunc_sat_f64_u(eD)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(aK)
	bQ = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693390796206899200
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = aY
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = r
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if Z != 0 {
		goto H
	}
	bR = Fn10115(m, 685352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bR)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dL
	Fn9394(m, b+1200, b+240, 2443128, b+224)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
I:
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	Fn3492(m, b+1200, l1, b+208)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aa = 5
	Fn9120(m, b+1200, aa)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dR
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	f = d + base.I32_trunc_sat_f64_u(eG)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eE
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dt)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = aW
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = eF
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(dM)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(dP)
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = eH
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dS)
	bU = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if ab != 0 {
		goto J
	}
	bV = Fn10115(m, 685400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bV)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	Fn9394(m, b+1200, b+192, 2443200, b+176)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
K:
	if base.I32_wrap_i64(x) != 72 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+T)+12))
	if bX == 0 {
		goto M
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	Fn10157(m, b+1232, b+96, 111680, 5235576)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	Fn9870(m, b+1248, b+80, b+64, b+48)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
N:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ec
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*float64)(unsafe.Add(a, uint32(l0))) = aV
	n = R
	goto x
a:
	return
i:
	Fn10017(m, 42, 97192)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(G)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(I)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(K)
	goto t
u:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ap
	Fn10157(m, b+1280, b+688, 111680, 6282096)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c0
	Fn9870(m, b+1200, b+672, b+656, b+640)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto j
v:
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	s = Fn10049(m, bp, 72)
	a = m.M
	t = d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cR
	Fn10109(m, s, L, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(s)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cU
	Fn9301(m, b+1200, b+544, b+528)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cW
	goto j
P:
	Fn10017(m, 42, 97192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aA
	goto d
b:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if da != 0 {
		goto Q
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(ew) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dc
	Fn9116(m, b+1200, b+432)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
R:
	m.G0 = b + 3552
	return
y:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	Fn9207(m, b+1312, b+464)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	z = d + base.I32_trunc_sat_f64_u(ev)
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bz) < 3 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bA) <= 2 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+bB)+16))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = p
f:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(az+-1) {
		goto T
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto g
	}
	goto b
z:
	if o&4398046511104 != 0 {
		P = b + 1200
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
e:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ay
	goto f
S:
	if p&4398046511104 != 0 {
		Q = b + 1072
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
g:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	aE = c9
	R = n
	S = b + 1312
	goto B
T:
	if az == 0 {
		goto g
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c8
	bC = Fn10003(m, b+448)
	a = m.M
	if bC != 0 {
		goto b
	}
	goto g
k:
	goto P
D:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(V)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(X)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(Z)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ab)
	goto K
L:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ee
	Fn10157(m, b+1216, b+160, 111680, 6282168)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ek
	Fn9870(m, b+1264, b+144, b+128, b+112)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto O
M:
	u = Fn10049(m, bv, 72)
	a = m.M
	v = d + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	Fn10109(m, u, ad, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(u)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = d8
	Fn9301(m, b+1200, b+ac, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ea
	goto N
}
func Fn3512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, b, aF, aG, aH, aI, aJ, D, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, i, E, aY, aZ, a0, a1, a2, u, a3, a4 int32
	var F, f, a5, a6, G, a7, a8, H, e, a9, ba, I, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, J, K, g, bq, L int32
	var br, bs, bt, bu, N, bv, bw, bx, by, bz, O, j, d, bA, bB, P int32
	var bC, bD, bE, bF, bG, bH, l, n, Q, bI, bJ, bK, R, h, bL, S int32
	var bM, bN, bO int32
	var c, bP, bQ, T, U, k, bR, bS, o, bT, bU, bV, V, W, bW, bX int64
	var X, bY, bZ, b0, b1, b2, b3, b4, b5, Y, b6, b7, b8, b9, ca, cb int64
	var cc, cd, Z, aa, ce, cf, ab, cg, ch, ac, ad, ci, cj, ck, cl, cm int64
	var cn, co, cp, ae, cq, cr, af, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, ag, cD, cE, cF, cG, ah, cH, cI, cJ, cK, cL, cM, p, v int64
	var ai, cN, cO, cP, cQ, cR, aj, ak, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, al, dd, de int64
	var df, dg, am, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, q, dy, dz, dA, dB, dC, an, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, r, dO, dP, dQ, dR, dS, dT, dU, dV, ao int64
	var ap, aq, dW, dX, dY, dZ, s, w, d0, ar, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, as, ee, ef, eg, eh, ei, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, at, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF int64
	var x, eG, y, au, av, aw, ax, ay, az, aA, aB, eH, eI, eJ, eK, z float64
	var A, eL, eM, aC, aD, eN, eO, eP, t, eQ, eR, eS, B, C, eT, eU float64
	var eV, eW, eX float64
	aE = m.G0
	b = aE - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1840) {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aF-(b+1840)) < 131073 {
		goto f
	}
	Fn8678(m, b+1840)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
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
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bQ
	Fn10157(m, b+1808, b+1248, 214592, 4582680)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = T
	Fn10157(m, b+3888, b+1232, 128032, 4582752)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = k
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bR
	if k == 0 {
		goto t
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if k != 7 {
		o = k
		y = x
		goto g
	}
	if base.I32_trunc_sat_f64_u(x) != 0 {
		o = k
		y = x
		goto g
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(l1)
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aJ + l1
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[24]))))
	eG = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	o = bS
	y = eG
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = o
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bV
	Fn10157(m, b+3888, b+1216, 105168, 4582824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bX
	Fn9881(m, b+1552, b+1200, b+1184)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(X+-1) {
		goto u
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto c
	}
d:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cb
	Fn3494(m, l0, l1, b+1088, b+1072)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 3904
	return
a:
	return
e:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cd
	Fn10157(m, b+3888, b+1056, 105208, 4582968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Z
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cf
	Fn9881(m, b+1520, b+1040, b+1024)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(ab+-1) {
		goto v
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto h
	}
i:
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c8
	Fn10157(m, b+1760, b+592, 105440, 4583472)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dc
	Fn9881(m, b+1376, b+576, b+560)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(al+-1) {
		goto w
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto j
	}
k:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dN
	Fn10157(m, b+1728, b+336, 262976, 4583904)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = r
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dO
	if r == 0 {
		goto x
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	N = base.I32_trunc_sat_f64_u(eS)
	if r != 7 {
		goto l
	}
	if N != 0 {
		goto l
	}
x:
	Fn10017(m, 42, 97192)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b1
	Fn10157(m, b+1776, b+1152, 105240, 4582896)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b5
	Fn9881(m, b+1536, b+1136, b+1120)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(Y+-1) {
		goto y
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto d
	}
	goto e
u:
	if X == 0 {
		goto c
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bZ
	aM = Fn10003(m, b+1168)
	a = m.M
	if aM != 0 {
		goto d
	}
	goto c
y:
	if Y == 0 {
		goto e
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b7
	aP = Fn10003(m, b+1104)
	a = m.M
	if aP == 0 {
		goto e
	}
	goto d
h:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ac
	ad = 4683840094610653184
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ad
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	Fn9900(m, b+1744, b+992, b+976)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cl
	Fn10157(m, b+1760, b+960, 105184, 4583040)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cp
	Fn9881(m, b+1488, b+944, b+928)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(ae+-1) {
		goto z
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(l1)
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	E = i + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1120)))
	eH = *(*float64)(unsafe.Add(a, uint32(E)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = af
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cs
	Fn10157(m, b+1696, b+896, 487464, 4583112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cw
	Fn10157(m, b+1664, b+880, 101728, 4583184)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	Fn9881(m, b+1648, b+864, b+848)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	Fn10157(m, b+3888, b+832, 97528, 4583256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = eI
	if ag&4294967167 != 67 {
		goto A
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cE
B:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4683518762337435648
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cH
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4693450307273752576
	Fn10143(m, b+3888, 3, b+1424)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	eK = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	u = Fn10106(m, 0, 2)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cK
	Fn10157(m, b+1632, b+800, 214592, 4583328)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cM
	Fn10157(m, b+3888, b+784, 128032, 4583400)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	if p == 0 {
		goto C
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if p != 7 {
		v = p
		A = z
		goto o
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		v = p
		A = z
		goto o
	}
C:
	v = 7
	A = float64(0)
o:
	F = 3
	Fn9120(m, b+1616, F)
	a = m.M
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	f = i + base.I32_trunc_sat_f64_u(eL)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(v)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(a5)
	a6 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if G != 0 {
		goto D
	}
	a7 = Fn10115(m, 605784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(a7)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	Fn9394(m, b+3888, b+768, 2360832, b+752)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
E:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cR
	Fn10112(m, u, 0, b+736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+u))) = 1
	H = 4
	Fn9120(m, b+1600, H)
	a = m.M
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	e = i + base.I32_trunc_sat_f64_u(eM)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cI)
	a9 = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(a9)
	ba = 1864
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(ba)
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eK
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aj
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if I != 0 {
		goto F
	}
	bb = Fn10115(m, 605824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bb)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cU
	Fn9394(m, b+3888, b+720, 2360904, b+704)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
G:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c2
	Fn9876(m, b+3888, b+688, b+672, b+656, b+640)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c6
	Fn3494(m, l0, l1, b+624, b+608)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
v:
	if ab == 0 {
		goto i
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ch
	aT = Fn10003(m, b+1008)
	a = m.M
	if aT == 0 {
		goto i
	}
	goto h
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
z:
	if ae == 0 {
		goto n
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cr
	aX = Fn10003(m, b+912)
	a = m.M
	if aX == 0 {
		goto n
	}
	goto m
A:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cG
	Fn9072(m, b+1472, b+816)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto B
D:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(G)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(I)
	goto G
j:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dg
	Fn10157(m, b+1728, b+528, 605704, 4583544)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = 0
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = am
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if dh != am {
		goto H
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.F64_gt(eN, float64(0)) != 0 {
		goto p
	}
I:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ds
	Fn10157(m, b+1712, b+480, 214592, 4583760)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = du
	Fn10157(m, b+1696, b+464, 3152, 4583832)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dw
	Fn7763(m, b+3888, b+448)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	q = dx
	t = eP
J:
	if base.I32_wrap_i64(q) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
w:
	if al == 0 {
		goto k
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = de
	bh = Fn10003(m, b+544)
	a = m.M
	if bh == 0 {
		goto k
	}
	goto j
p:
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dn
	Fn10157(m, b+1712, b+432, 214592, 4583616)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	Fn10157(m, b+1696, b+416, 3152, 4583688)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	q = dq
	t = eO
	goto J
H:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dl
	bj = Fn10149(m, b+512, b+496)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 1 {
		goto I
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = t
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dB
	J = 3
	Fn9120(m, b+1680, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	g = K + base.I32_trunc_sat_f64_u(eQ)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = t
	bq = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681907428046929920
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(q)
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = eR
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(dC)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(J)
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	if L != 0 {
		goto K
	}
	br = Fn10115(m, 605904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(br)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dF
	Fn9394(m, b+3888, b+400, 2360976, b+384)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
L:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dJ
	Fn6919(m, b+1584, l1, b+368, b+352)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
	goto b
K:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(L)
	goto L
l:
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dQ
	Fn10157(m, b+1696, b+320, 97528, 4583976)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if dR&4294967167 != 67 {
		goto M
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dT
N:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4693452231419101184
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 0
	Fn10143(m, b+1664, 3, b+1312)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	Fn10157(m, b+1648, b+288, 214592, 4584048)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dZ
	Fn10157(m, b+3888, b+272, 128032, 4584120)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	if s == 0 {
		goto O
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if s != 7 {
		w = s
		C = B
		goto r
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		w = s
		C = B
		goto r
	}
O:
	w = 7
	C = float64(0)
r:
	O = 4
	Fn9120(m, b+1632, O)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	d = j + base.I32_trunc_sat_f64_u(eT)
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = eU
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(d0)
	bA = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bA)
	bB = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bB)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4693368118779576320
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	if P != 0 {
		goto P
	}
	bC = Fn10115(m, 606008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bC)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	Fn9394(m, b+3888, b+256, 2361048, b+240)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
Q:
	if base.I32_wrap_i64(r) != 72 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+N)+12))
	if bE == 0 {
		goto S
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	Fn10157(m, b+1616, b+160, 111680, 4584192)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eb
	Fn9870(m, b+3888, b+144, b+128, b+112)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
s:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eu
	R = 3
	Fn9120(m, b+1680, R)
	a = m.M
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	h = j + base.I32_trunc_sat_f64_u(eV)
	bL = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693352519458357248
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = eW
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ev)
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = eX
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(ew)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if S != 0 {
		goto T
	}
	bM = Fn10115(m, 606056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bM)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ez
	Fn9394(m, b+3888, b+48, 2361120, b+32)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
U:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	Fn6919(m, b+1568, l1, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eF
	goto b
M:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dV
	Fn9072(m, b+3888, b+304)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto N
P:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(P)
	goto Q
R:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ei
	Fn10157(m, b+1600, b+224, 111680, 6262512)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	Fn9870(m, b+3888, b+208, b+192, b+176)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto s
S:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	l = Fn10049(m, bH, 72)
	a = m.M
	n = j + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	Fn10109(m, l, Q, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(l)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	Fn9301(m, b+3888, b+80, b+64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto s
T:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(S)
	goto U
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b3, b, b4, b5, ai, c, h, b6, i, K, b7, aj, ak, al, b8, b9 int32
	var am, j, ca, k, L, cb, an, ao, ap, cc, cd, ce, cf, aq, l, cg int32
	var n, N, ch, ar, as, at, ci, cj, au, o, ck, p, O, cl, av, aw int32
	var ax, cm, cn, ay, q, co, r, P, cp, az, aA, aB, cq, cr, aC, s int32
	var cs, t, Q, ct, aD, aE, aF, cu, cv, cw, cx, aG, cy, cz, cA, cB int32
	var aH, aI, aJ, cC, aK, aL, aM, aN, g, cD, u, R, cE, aO, aP, aQ int32
	var aR, cF, aS, v, cG, w, S, cH, aT, aU, aV, cI, cJ, cK, aW, x int32
	var cL, y, T, cM, aX, aY, aZ, cN, cO, a0, z, cP, A, U, cQ, a1 int32
	var a2, a3, cR, cS, a4, B, cT, C, V, cU, a5, a6, a7, cV, cW, a8 int32
	var D, cX, E, W, cY, a9, ba, bb, cZ, c0, c1, bc, F, c2, G, X int32
	var c3, bd, be, bf, c4, c5, bg, H, c6, I, Y, c7, bh, bi, bj, c8 int32
	var c9, da, db, dc int32
	var d, dd, de, df, dg, dh, di, Z, aa, bk, bl, dj, dk, dl, dm, dn int64
	var do, bm, bn, dp, dq, dr, ds, bo, dt, du, dv, dw, dx, dy, dz, dA int64
	var ab, ac, bp, bq, dB, dC, dD, dE, dF, dG, br, bs, dH, dI, dJ, dK int64
	var dL, dM, bt, bu, dN, dO, dP, dQ, dR, dS, dT, dU, ad, ae, bv, bw int64
	var dV, dW, bx, by, dX, dY, bz, dZ, d0, d1, bA, bB, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, J, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, bC, bD, em, en, bE, bF, eo, ep, eq, er, es, et, eu, ev, bG int64
	var bH, ew, ex, ey, ez, eA, eB, eC, eD, bI, bJ, bK, bL, eE, eF, eG int64
	var eH, eI, eJ, bM, bN, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int64
	var eV, bO, bP, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bQ, bR, bS int64
	var bT, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, bU, bV, fi int64
	var fj, fk, fl, fm, fn, bW int64
	var fo, fp, fq, fr, bX, bY, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB float64
	var e, bZ, af, b0, f, b1, ag, b2, ah, fC, fD, fE, fF, fG, fH, fI float64
	var fJ, fK, fL, fM, fN, fO, fP, fQ float64
	b3 = m.G0
	b = b3 - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(b4-(b+1200)) < 131073 {
		goto c
	}
	Fn8678(m, b+1200)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = de
	ai = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fo = *(*float64)(unsafe.Add(a, uint32(l3)))
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if df == 7 {
		goto t
	}
	h = ai
u:
	if h == 0 {
		i = ai
		goto v
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = b6
v:
	if i == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[31])))
	if int32(uint32(K)>>16) != i {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aj = c + b7
	ak = K & 65535
	al = ak << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dg
	fp = *(*float64)(unsafe.Add(a, uint32(aj+al+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fp
w:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Z
	bk = 4683238386872352768
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bk
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aa
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bk
	Fn9870(m, b+3264, b+960, b+944, b+928)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	am = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l3)))
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dl == 7 {
		goto x
	}
	j = am
y:
	if j == 0 {
		k = am
		goto z
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ca
z:
	if k == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[32])))
	if int32(uint32(L)>>16) != k {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	an = c + cb
	ao = L & 65535
	ap = ao << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dm
	fr = *(*float64)(unsafe.Add(a, uint32(an+ap+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fr
A:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bm
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dq
	Fn9881(m, b+3264, b+896, b+880)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ds
	Fn10157(m, b+1184, b+864, 123504, 3820992)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(bo+-1) {
		goto B
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto f
	}
b:
	ay = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l3)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dJ == 7 {
		goto C
	}
	q = ay
D:
	if q == 0 {
		r = ay
		goto E
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = co
E:
	if r == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[33])))
	if int32(uint32(P)>>16) != r {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	az = c + cp
	aA = P & 65535
	aB = aA << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dK
	fx = *(*float64)(unsafe.Add(a, uint32(az+aB+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fx
F:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dO
	Fn9881(m, b+3264, b+704, b+688)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dQ
	aC = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dR == 7 {
		goto G
	}
	s = aC
H:
	if s == 0 {
		t = aC
		goto I
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cs
I:
	if t == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[34])))
	if int32(uint32(Q)>>16) != t {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aD = c + ct
	aE = Q & 65535
	aF = aE << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dS
	fz = *(*float64)(unsafe.Add(a, uint32(aD+aF+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fz
J:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ad
	bv = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bv
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ae
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	Fn9870(m, b+3264, b+656, b+640, b+624)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw == 0 {
		goto K
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bx
	by = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = by
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	Fn9303(m, b+1136, b+608, b+592, 1230706525)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aG = c + l1
	fA = *(*float64)(unsafe.Add(a, uint32(aG)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = fA
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dZ
	Fn10157(m, b+1104, b+576, 442360, 6218232)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d1
	Fn10157(m, b+1088, b+560, 442472, 6218304)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if base.I32_wrap_i64(bA) == 4 {
		goto L
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if bB&4294967295 != 4 {
		goto M
	}
L:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d5
	Fn9070(m, b+3264, 7, b+512, b+496)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	fB = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	J = d6
	ah = fB
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = ah
	aN = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l3)))
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eb == 7 {
		goto O
	}
	g = aN
P:
	if g == 0 {
		u = aN
		goto Q
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	u = cD
Q:
	if u == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[35])))
	if int32(uint32(R)>>16) != u {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aO = c + cE
	aP = R & 65535
	aQ = 3
	aR = aP << (uint(aQ) % 32)
	*(*float64)(unsafe.Add(a, uint32(aO+aR+R&65528)+8)) = ah
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aR&524224))) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < uint32(aQ) {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eh
	aS = 0
	fD = *(*float64)(unsafe.Add(a, uint32(l3)))
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ei == 7 {
		goto R
	}
	v = aS
S:
	if v == 0 {
		w = aS
		goto T
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cG
T:
	if w == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[36])))
	if int32(uint32(S)>>16) != w {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aT = c + cH
	aU = S & 65535
	aV = aU << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ej
	fE = *(*float64)(unsafe.Add(a, uint32(aT+aV+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fE
U:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bC
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = en
	Fn10157(m, b+3264, b+432, 127160, 3821496)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bF
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eq
	Fn9870(m, b+3264, b+416, b+400, b+384)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aW = 0
	fF = *(*float64)(unsafe.Add(a, uint32(l3)))
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if es == 7 {
		goto V
	}
	x = aW
W:
	if x == 0 {
		y = aW
		goto X
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cL
X:
	if y == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[37])))
	if int32(uint32(T)>>16) != y {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aX = c + cM
	aY = T & 65535
	aZ = aY << 3
	et = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = et
	fG = *(*float64)(unsafe.Add(a, uint32(aX+aZ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fG
Y:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ex
	Fn9881(m, b+3264, b+352, b+336)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ez
	a0 = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l3)))
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eA == 7 {
		goto Z
	}
	z = a0
aa:
	if z == 0 {
		A = a0
		goto ab
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cP
ab:
	if A == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[38])))
	if int32(uint32(U)>>16) != A {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a1 = c + cQ
	a2 = U & 65535
	a3 = a2 << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eB
	fI = *(*float64)(unsafe.Add(a, uint32(a1+a3+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fI
ac:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bJ
	bK = 4687777995505532928
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eE
	Fn9870(m, b+3264, b+304, b+288, b+272)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a4 = 0
	fJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eG == 7 {
		goto ad
	}
	B = a4
ae:
	if B == 0 {
		C = a4
		goto af
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cT
af:
	if C == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[39])))
	if int32(uint32(V)>>16) != C {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a5 = c + cU
	a6 = V & 65535
	a7 = a6 << 3
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eH
	fK = *(*float64)(unsafe.Add(a, uint32(a5+a7+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fK
ag:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eL
	Fn9881(m, b+3264, b+240, b+224)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eN
	a8 = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eO == 7 {
		goto ah
	}
	D = a8
ai:
	if D == 0 {
		E = a8
		goto aj
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cX
aj:
	if E == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[40])))
	if int32(uint32(W)>>16) != E {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	a9 = c + cY
	ba = W & 65535
	bb = ba << 3
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eP
	fM = *(*float64)(unsafe.Add(a, uint32(a9+bb+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fM
ak:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eV
	Fn10157(m, b+3264, b+192, 131176, 3821856)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bP
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eY
	Fn9870(m, b+3264, b+176, b+160, b+144)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e1
	bc = 0
	fN = *(*float64)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e2 == 7 {
		goto al
	}
	F = bc
am:
	if F == 0 {
		G = bc
		goto an
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = c2
an:
	if G == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[41])))
	if int32(uint32(X)>>16) != G {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bd = c + c3
	be = X & 65535
	bf = be << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = e3
	fO = *(*float64)(unsafe.Add(a, uint32(bd+bf+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fO
ao:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bR
	bS = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bS
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e6
	Fn9870(m, b+3264, b+112, b+96, b+80)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e9
	bg = 0
	fP = *(*float64)(unsafe.Add(a, uint32(l3)))
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fa == 7 {
		goto ap
	}
	H = bg
aq:
	if H == 0 {
		I = bg
		goto ar
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = c6
ar:
	if I == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[42])))
	if int32(uint32(Y)>>16) != I {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bh = c + c7
	bi = Y & 65535
	bj = bi << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = fb
	fQ = *(*float64)(unsafe.Add(a, uint32(bh+bj+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fQ
as:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fh
	Fn10157(m, b+3264, b+48, 127048, 3822072)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bV
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fk
	Fn9870(m, b+3264, b+32, b+16, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if db == 0 {
		goto at
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fn
au:
	m.G0 = b + 3280
	return
a:
	return
t:
	h = base.I32_trunc_sat_f64_u(fo)
	goto u
d:
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = di
	Fn9162(m, b+3264, b+976, 444072, 3820848)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto w
x:
	j = base.I32_trunc_sat_f64_u(fq)
	goto y
e:
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = do
	Fn9162(m, b+3264, b+912, 444040, 3820920)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto A
f:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dw
	aq = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l3)))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dx == 7 {
		goto av
	}
	l = aq
aw:
	if l == 0 {
		n = aq
		goto ax
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cg
ax:
	if n == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[43])))
	if int32(uint32(N)>>16) != n {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ar = c + ch
	as = N & 65535
	at = as << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dy
	ft = *(*float64)(unsafe.Add(a, uint32(ar+at+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = ft
ay:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	bp = 4683223543465377792
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bp
	Fn9870(m, b+3264, b+816, b+800, b+784)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	au = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l3)))
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dD == 7 {
		goto az
	}
	o = au
aA:
	if o == 0 {
		p = au
		goto aB
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = ck
aB:
	if p == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[44])))
	if int32(uint32(O)>>16) != p {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	av = c + cl
	aw = O & 65535
	ax = aw << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = dE
	fv = *(*float64)(unsafe.Add(a, uint32(av+ax+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = fv
aC:
	br = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dI
	Fn9881(m, b+3264, b+752, b+736)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
B:
	if bo == 0 {
		goto b
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = du
	cf = Fn10003(m, b+848)
	a = m.M
	if cf == 0 {
		goto b
	}
	goto f
av:
	l = base.I32_trunc_sat_f64_u(fs)
	goto aw
r:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dA
	Fn9162(m, b+3264, b+832, 444072, 3821064)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ay
az:
	o = base.I32_trunc_sat_f64_u(fu)
	goto aA
s:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dG
	Fn9162(m, b+3264, b+768, 444040, 3821136)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto aC
C:
	q = base.I32_trunc_sat_f64_u(fw)
	goto D
g:
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dM
	Fn9162(m, b+3264, b+720, 444576, 3821208)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto F
G:
	s = base.I32_trunc_sat_f64_u(fy)
	goto H
h:
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dU
	Fn9162(m, b+3264, b+672, 444056, 3821280)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto J
K:
	Fn10017(m, 42, 96824)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if bA == 1 {
		aH = b + 1136
		goto aD
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d8
	Fn9067(m, b+3264, b+544)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aH = b + 3264
aD:
	e = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aF:
	if bB == 1 {
		aK = b + 1088
		goto aG
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ea
	Fn9067(m, b+3248, b+528)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aK = b + 3248
aG:
	f = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
aI:
	J = 1
	ah = base.F64_convert_i32_s(aM | aJ)
	goto N
aE:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aI = 0
		goto aJ
	}
	bZ = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bZ)), e)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aK
	}
	b0 = af
aL:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b0))
aJ:
	aJ = aI
	goto aF
aK:
	b0 = base.F64_add(af, bZ)
	goto aL
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aL = 0
		goto aM
	}
	b1 = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), b1)), f)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aN
	}
	b2 = ag
aO:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
aM:
	aM = aL
	goto aI
aN:
	b2 = base.F64_add(ag, b1)
	goto aO
O:
	g = base.I32_trunc_sat_f64_u(fC)
	goto P
i:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ef
	Fn9166(m, b+3264, b+480, 444232, b+464, 3821352, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto j
R:
	v = base.I32_trunc_sat_f64_u(fD)
	goto S
k:
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = el
	Fn9162(m, b+3264, b+448, 443768, 3821424)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto U
V:
	x = base.I32_trunc_sat_f64_u(fF)
	goto W
l:
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ev
	Fn9162(m, b+3264, b+368, 444040, 3821568)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto Y
Z:
	z = base.I32_trunc_sat_f64_u(fH)
	goto aa
m:
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eD
	Fn9162(m, b+3264, b+320, 444072, 3821640)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ac
ad:
	B = base.I32_trunc_sat_f64_u(fJ)
	goto ae
n:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eJ
	Fn9162(m, b+3264, b+256, 444040, 3821712)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto ag
ah:
	D = base.I32_trunc_sat_f64_u(fL)
	goto ai
o:
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eR
	Fn9162(m, b+3264, b+208, 443768, 3821784)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ak
al:
	F = base.I32_trunc_sat_f64_u(fN)
	goto am
p:
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e5
	Fn9162(m, b+3264, b+128, 444056, 3821928)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ao
ap:
	H = base.I32_trunc_sat_f64_u(fP)
	goto aq
q:
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fd
	Fn9162(m, b+3264, b+64, 444624, 3822000)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto as
at:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto au
}
func Fn4351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aV, b, aW, aX, aY, d, k, H, aZ, u, v, I, w, e, J, a0 int32
	var a1, K, a2, a3, a4, a5, L, a6, a7, i, a8, a9, ba, bb, bc, N int32
	var bd, be, O, bf, P, Q, bg, R, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, S, bB, bC, T int32
	var bD, U, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, V, f, bP int32
	var W, bQ, bR, bS, bT, bU, bV, l, n, X, bW, bX, bY int32
	var c, Y, Z, aa, bZ, ab, b0, b1, b2, b3, g, b4, b5, b6, b7, h int64
	var ac, ad, b8, b9, ae, af, ca, ag, cb, x, y, ah, cc, cd, ce, ai int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, o int64
	var cu, cv, cw, cx, cy, z, A, cz, cA, cB, cC, p, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, aj, cN, cO, cP, cQ, cR, cS, B, C, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, ak, al, c3, c4, c5, c6, q int64
	var c7, c8, c9, da, db, dc, dd, de, am, df, dg, dh, an, di, dj, ao int64
	var ap, dk, dl, aq, ar, dm, dn, do, dp, dq, dr, ds, dt, as, at, du int64
	var dv, dw, dx, j, au, dy, dz, av, aw, dA, dB, dC, r, dD, dE, dF int64
	var dG, D, E, dH, dI, dJ, dK, s, dL, dM, dN, dO, dP, dQ, ax, dR int64
	var dS, dT, dU, dV, dW, F, G, dX, dY, dZ, d0, d1, d2, d3, d4, ay int64
	var az, d5, d6, d7, d8, aA, d9, t, ea, eb, ec, ed, aB, aC, ee, ef int64
	var aD, eg, eh, ei, aE, aF, ej, ek, el, em, en, eo, ep, eq, aG, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, aH, aI, eH, aJ, aK, aL, eI, aM, aN, eJ, aO, aP, aQ float64
	var eK, eL, aR, aS, eM, aT, aU, eN, eO, eP float64
	aV = m.G0
	b = aV - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aW-(b+1648)) < 131073 {
		goto m
	}
	Fn8678(m, b+1648)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
m:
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
	aY = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10114(m, l1, 1)
	a = m.M
	H = d + k
	eE = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = eE
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(Y)
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto x
	}
	Fn10056(m, k)
	a = m.M
x:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aa
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bZ
	ab = aa & 4294967295
	if ab == 72 {
		u = aY
		goto y
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b1
	Fn9115(m, b+1616, b+1168)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b3
	Fn10116(m, b+1152)
	a = m.M
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	u = base.I32_trunc_sat_f64_u(eF)
y:
	v = d + u
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	I = base.I32_trunc_sat_f64_u(eG)
	w = d + I
	e = 0
b:
	if ab != 72 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if J <= e {
		goto c
	}
	if uint32(J) <= uint32(e) {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a0) <= uint32(e) {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+a1+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = af
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ca
	if base.I32_wrap_i64(af) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(I)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ag
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cb
	Fn9424(m, b+1552, b+1104, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
B:
	i = e + 1
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	Fn10157(m, b+1376, b+1088, 710344, 5599248)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ah
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cc
	if base.I32_wrap_i64(ah) != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eH))))
	aJ = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aJ
	aL = aJ
D:
	if base.F64_ne(aL, float64(0)) != 0 {
		e = i
		goto b
	}
E:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ci
	Fn10157(m, b+1504, b+1056, 3152, 5599320)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bc == 0 {
		goto F
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cm
	N = 1
	Fn9166(m, b+1376, b+1040, 3152, b+1024, 5599392, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = co
	O = N
G:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if cp != 0 {
		goto H
	}
	if u == 0 {
		goto I
	}
H:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cr
	Fn9116(m, b+1376, b+1008)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
I:
	if O == 0 {
		goto J
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
n:
	m.G0 = b + 3696
	return
a:
	return
c:
	O = 0
	goto G
d:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ae
	goto e
z:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b5
	Fn9207(m, b+1376, b+1136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b7
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a3) < 3 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a4) <= 2 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+a5)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(ad+-1) {
		goto L
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto c
	}
	i = e
	goto f
A:
	if g&4398046511104 != 0 {
		K = b + 1376
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ac
	goto h
K:
	if h&4398046511104 != 0 {
		L = b + 1344
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
L:
	if ad == 0 {
		i = e
		goto f
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b9
	a6 = Fn10003(m, b+1120)
	a = m.M
	if a6 != 0 {
		goto c
	}
	i = e
	goto f
M:
	if base.I32_wrap_i64(ai) != 1 {
		e = i
		goto b
	}
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		e = i
		goto b
	}
	goto E
C:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ce
	Fn9872(m, b+1536, b+1072)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if ai != 1 {
		goto M
	}
	aL = aK
	goto D
F:
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = o
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cu
	if o == 0 {
		goto o
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	P = base.I32_trunc_sat_f64_u(eI)
	if o != 7 {
		goto N
	}
	if P == 0 {
		goto o
	}
N:
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	bg = Fn10113(m, Q+6261, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bg)
	R = base.I32_wrap_i64(o)
	if R == 81 {
		goto O
	}
	if R != 72 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+P)+12))
	if bh == 0 {
		goto Q
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cy
	Fn10157(m, b+1376, b+848, 129848, 5599464)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = A
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cC
	Fn9870(m, b+1568, b+832, b+816, b+800)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
R:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cK
p:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = am
	df = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = df
	if base.I32_wrap_i64(am) != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bs = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(eJ))))
	aO = base.F64_convert_i32_u(bs)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = aO
	aQ = aO
T:
	if base.F64_eq(aQ, float64(1)) != 0 {
		goto q
	}
r:
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dx
	Fn10157(m, b+1376, b+656, 710344, 5599752)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = au
	if j == 0 {
		goto U
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	S = base.I32_trunc_sat_f64_u(eK)
	if j != 7 {
		goto s
	}
	if S != 0 {
		goto s
	}
U:
	Fn10017(m, 42, 97192)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = de
	goto p
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = q
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	Fn9052(m, b+1376, b+896, b+880, b+864)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dc
	goto t
o:
	Fn10017(m, 42, 97192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c2
	Fn10157(m, b+1456, b+736, 129848, 6305856)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c3
	Fn9870(m, b+1584, b+720, b+704, b+688)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto p
O:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cM
	Fn8778(m, b+1312, b+992)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aj+-1) {
		goto V
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto u
	}
	goto i
Q:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = p
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	Fn8724(m, b+1376, b+784, b+768, b+752)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cI
	goto R
u:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cS
	Fn10157(m, b+1376, b+960, 129848, 5599536)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = B
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cW
	Fn9870(m, b+1376, b+944, b+928, b+912)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cY
	goto t
V:
	if aj == 0 {
		goto i
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cO
	bl = Fn10003(m, b+976)
	a = m.M
	if bl == 0 {
		goto i
	}
	goto u
q:
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dj
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ap
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn9878(m, b+1376, b+96, b+80)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn10157(m, b+1376, b+64, 3152, 5599608)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dn
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if bw == 0 {
		goto W
	}
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dr
	Fn9166(m, b+1376, b+48, 3152, b+32, 5599680, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dt
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = at
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	du = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dv
	Fn9878(m, l0, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto n
X:
	if base.I32_wrap_i64(an) != 1 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(aP) != 1 {
		goto r
	}
	goto q
S:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dh
	Fn9872(m, b+1632, b+672)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	an = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if an != 1 {
		goto X
	}
	aQ = aP
	goto T
W:
	Fn10017(m, 42, 96824)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dz
	Fn10157(m, b+1376, b+640, 3152, 5599824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = av
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dC
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = r
	if r == 0 {
		goto v
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	T = base.I32_trunc_sat_f64_u(eL)
	if r != 7 {
		goto Y
	}
	if T == 0 {
		goto v
	}
Y:
	bD = Fn10113(m, Q+6262, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(bD)
	U = base.I32_wrap_i64(r)
	if U == 81 {
		goto Z
	}
	if U != 72 {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+T)+12))
	if bE == 0 {
		goto ab
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dG
	Fn10157(m, b+1376, b+480, 97256, 5600112)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dK
	Fn9870(m, b+1376, b+464, b+448, b+432)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
j:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = aT
	aU = aT
	aC = aB
ac:
	V = 4
	Fn9120(m, b+1472, V)
	a = m.M
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	f = d + base.I32_trunc_sat_f64_u(eN)
	bP = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694350532418994176
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eO
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ee)
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = eP
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ef)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = aU
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if W != 0 {
		goto ad
	}
	bQ = Fn10115(m, 755184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bQ)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ei
	Fn9394(m, b+1376, b+304, 2500080, b+288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
ae:
	if base.I32_wrap_i64(j) != 72 {
		goto af
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+S)+12))
	if bS == 0 {
		goto ag
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	Fn10157(m, b+1408, b+208, 111680, 5600256)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eo
	Fn9870(m, b+1440, b+192, b+176, b+160)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
k:
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eD
	goto n
l:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = t
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	Fn9106(m, b+1376, b+528, b+512, b+496)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto j
v:
	Fn10017(m, 42, 97192)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d4
	Fn10157(m, b+1424, b+368, 97256, 6306000)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	Fn9870(m, b+1376, b+352, b+336, b+320)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aA
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d9
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aU = eM
	aC = aA
	goto ac
Z:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dQ
	Fn8778(m, b+1232, b+624)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(ax+-1) {
		goto ah
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto w
	}
	goto l
ab:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = s
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	Fn8733(m, b+1376, b+416, b+400, b+384)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto j
w:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dW
	Fn10157(m, b+1376, b+592, 97256, 5600184)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d0
	Fn9870(m, b+1376, b+576, b+560, b+544)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto j
ah:
	if ax == 0 {
		goto l
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dS
	bI = Fn10003(m, b+608)
	a = m.M
	if bI == 0 {
		goto l
	}
	goto w
ad:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(W)
	goto ae
af:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ev
	Fn10157(m, b+1392, b+272, 111680, 6306072)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eB
	Fn9870(m, b+1376, b+256, b+240, b+224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto k
ag:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	l = Fn10049(m, bV, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eq
	Fn10109(m, l, X, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	er = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = et
	Fn9301(m, b+1440, b+128, b+112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a1, b, a2, a3, a4, d, s, H, g, a5, h, t, a6, I, J, K int32
	var a7, a8, a9, ba, bb, bc, bd, be, L, i, bf, j, u, bg, N, O int32
	var P, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, Q, k, bA, l, v, bB, R, S, T, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, U, n, bQ, o, w int32
	var bR, V, W, X, bS, bT, bU, bV, bW, Y, bX, bY, Z, bZ, b0, x int32
	var aa, ab, ac, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, p, cc int32
	var cd, ad, ce, cf, cg int32
	var c, ae, ch, ci, cj, ck, cl, cm, y, z, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, af, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, ag, ah, cL, cM, cN, cO, cP, cQ, cR, cS, ai, aj, e int64
	var ak, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, al, am, an, ao, c3 int64
	var c4, c5, c6, ap, aq, c7, c8, ar, as, c9, da, at, db, dc, A, dd int64
	var de, df, au, av, aw, ax, B, dg, dh, di, dj, dk, ay, az, dl, dm int64
	var aA, aB, dn, do, aC, aD, f, aE, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, aF, aG, aH, aI, dz, dA, dB, dC, aJ, aK, aL, dD, dE, aM int64
	var aN, aO, aP, aQ, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, q, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, C, aR, d7, d8, d9, aS, aT, D, E, ea, eb, ec, ed, ee, ef int64
	var r, eg, eh, ei, ej, ek, el, aU, em, en, aV, aW, eo, ep, eq, er int64
	var es, et, aX, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, F, G, aY float64
	var aZ, a0, eK float64
	a1 = m.G0
	b = a1 - 3744
	m.G0 = b
	if 33030144 <= uint32(b+1696) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(a2-(b+1696)) < 131073 {
		goto d
	}
	Fn8678(m, b+1696)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	a4 = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Fn10114(m, l1, 1)
	a = m.M
	H = d + s
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = ex
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto m
	}
	Fn10056(m, s)
	a = m.M
m:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	ey = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto n
	}
	g = 0
o:
	if g == 0 {
		h = a4
		goto p
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = a5
p:
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(t)>>16) != h {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	I = d + a6
	J = t & 65535
	K = J << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ck
	ez = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ez
q:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = z
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cs
	Fn9876(m, b+1440, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cu
	Fn10157(m, l0, b+1184, 3152, 6086400)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cy
	Fn10157(m, b+1440, b+1168, 139696, 6086472)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	af = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = af
	cA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cA
	bb = Fn10129(m, b+1152, 595240, 10)
	a = m.M
	if bb == 0 {
		goto f
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cC
	Fn10157(m, b+1680, b+1136, 594632, 6086544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cE
	Fn10157(m, b+1664, b+1120, 139696, 6086616)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cG
	be = Fn10129(m, b+1104, 593944, 8)
	a = m.M
	if be == 0 {
		goto f
	}
	L = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cH == 7 {
		goto r
	}
	i = L
s:
	if i == 0 {
		j = L
		goto t
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = bf
t:
	if j == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[47])))
	if int32(uint32(u)>>16) != j {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	N = d + bg
	O = u & 65535
	P = O << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cI
	eB = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eB
u:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ag
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cM
	Fn10157(m, b+1616, b+1072, 594632, 6086760)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cO
	Fn10157(m, b+1600, b+1056, 594416, 6086832)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cQ
	Fn10157(m, b+1584, b+1040, 183536, 6086904)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cS
	Fn10157(m, b+1568, b+1024, 593888, 6086976)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ai = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aj
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cU
	Fn8869(m, b+1536, b+1008, b+992, b+976)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c0
	Fn4507(m, b+1632, b+960, b+944, b+928)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c2
	Fn10157(m, b+1440, b+912, 3152, 6087048)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	Fn10157(m, b+1440, b+896, 183536, 6087120)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ao
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	Fn9887(m, b+1440, b+880, b+864)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
c:
	Fn9120(m, b+1440, 2)
	a = m.M
	es = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	eK = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = d + base.I32_trunc_sat_f64_u(eK)
	cc = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4695741345908654080
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cd)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if ad != 0 {
		goto v
	}
	ce = Fn10115(m, 893224)
	a = m.M
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ce)
	eu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn9394(m, b+1440, b+16, 2611104, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
w:
	m.G0 = b + 3744
	return
a:
	return
n:
	g = base.I32_trunc_sat_f64_u(ey)
	goto o
e:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cm
	Fn9162(m, b+1440, b+1264, 872088, 6086328)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto q
x:
	Fn10017(m, 42, 96824)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c6
	Fn10157(m, b+1440, b+848, 139696, 6087192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ap
	bs = Fn10129(m, b+832, 594400, 9)
	a = m.M
	if bs == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c8
	Fn10157(m, b+1440, b+816, 594416, 6087264)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ar
	Fn10157(m, b+1616, b+800, 183536, 6087336)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = da
	Fn10157(m, b+1600, b+784, 268120, 6087408)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if at == 0 {
		goto b
	}
	if at != 7 {
		goto y
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(eC) == 0 {
		goto b
	}
y:
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dc
	Fn10157(m, b+1440, b+768, 594632, 6087480)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = A
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dd
	if A == 0 {
		goto b
	}
	if A != 7 {
		goto z
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(eD) == 0 {
		goto b
	}
z:
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = df
	Fn10157(m, b+1440, b+752, 594632, 6087552)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	Fn10157(m, b+1440, b+736, 183536, 6087624)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	Fn10157(m, b+1440, b+720, 268120, 6087696)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = B
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dg
	if B == 0 {
		goto A
	}
	if B != 7 {
		goto b
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(eE) != 0 {
		goto b
	}
A:
	Q = 0
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dh == 7 {
		goto B
	}
	k = Q
C:
	if k == 0 {
		l = Q
		goto D
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = bA
D:
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[49])))
	if int32(uint32(v)>>16) != l {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	R = d + bB
	S = v & 65535
	T = S << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = di
	eG = *(*float64)(unsafe.Add(a, uint32(R+T+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eG
E:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ay
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dm
	Fn10157(m, b+1440, b+688, 594632, 6087840)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	Fn10157(m, b+1584, b+672, 183536, 6087912)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = do
	Fn10157(m, b+1568, b+656, 593888, 6087984)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aC = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aC
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aD
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dq
	Fn8869(m, b+1536, b+640, b+624, b+608)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dw
	Fn4507(m, b+1520, b+592, b+576, b+560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dy
	Fn10157(m, b+1440, b+544, 594416, 6088056)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	Fn10157(m, b+1440, b+528, 183536, 6088128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aI
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	Fn9887(m, b+1440, b+512, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto c
r:
	i = base.I32_trunc_sat_f64_u(eA)
	goto s
g:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cK
	Fn9162(m, b+1440, b+1088, 625464, 6086688)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto u
b:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dC
	Fn10157(m, b+1440, b+480, 139696, 6088200)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	bM = Fn10129(m, b+464, 622776, 13)
	a = m.M
	if bM == 0 {
		goto c
	}
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aL
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dE
	Fn10157(m, b+1440, b+448, 626648, 6088272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	Fn10157(m, b+1440, b+432, 183536, 6088344)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn10157(m, b+1584, b+416, 268120, 6088416)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if aQ == 0 {
		goto F
	}
	if aQ != 7 {
		goto i
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(eH) != 0 {
		goto i
	}
F:
	U = 0
	eI = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto G
	}
	n = U
H:
	if n == 0 {
		o = U
		goto I
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bQ
I:
	if o == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[50])))
	if int32(uint32(w)>>16) != o {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	V = d + bR
	W = w & 65535
	X = W << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dG
	eJ = *(*float64)(unsafe.Add(a, uint32(V+X+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eJ
J:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dM
	Fn10157(m, b+1552, b+336, 626648, 6088560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dO
	Fn10157(m, b+1536, b+320, 183536, 6088632)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dQ
	Fn10157(m, b+1488, b+304, 593888, 6088704)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dU
	Fn9900(m, b+1440, b+288, b+272)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if q == 0 {
		goto K
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if q != 7 {
		C = q
		G = F
		goto k
	}
	if base.I32_trunc_sat_f64_u(F) != 0 {
		C = q
		G = F
		goto k
	}
K:
	Y = Fn10106(m, 0, 2)
	a = m.M
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dW
	Fn10157(m, b+1472, b+256, 626648, 6088776)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	Fn10157(m, b+1456, b+240, 183536, 6088848)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d0
	Fn10112(m, Y, 0, b+224)
	a = m.M
	x = Y
L:
	*(*int32)(unsafe.Add(a, uint32(d+x))) = 1
	C = 72
	G = base.F64_convert_i32_u(x)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = G
	aa = 0
	ab = Fn10106(m, aa, 2)
	a = m.M
	ac = d + ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa
	aY = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aY
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d9
	Fn9212(m, b+1440, b+208, b+192)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = aY
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	b4 = Fn10113(m, b3+8080, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if b5 == b2 {
		goto M
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	Fn10157(m, b+1440, b+176, 269488, 6089352)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	Fn9870(m, b+1440, b+160, b+144, b+128)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ef
N:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(aU+-1) {
		goto O
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto l
	}
	goto c
B:
	k = base.I32_trunc_sat_f64_u(eF)
	goto C
h:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dk
	Fn9162(m, b+1440, b+704, 625464, 6087768)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto E
i:
	Z = Fn10106(m, 0, 2)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d2
	Fn10157(m, b+1568, b+400, 626648, 6088920)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d4
	Fn10157(m, b+1552, b+384, 183536, 6088992)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d6
	Fn10112(m, Z, 0, b+368)
	a = m.M
	x = Z
	goto L
G:
	n = base.I32_trunc_sat_f64_u(eI)
	goto H
j:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dI
	Fn9162(m, b+1440, b+352, 625464, 6088488)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto J
M:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = r
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn9187(m, b+1440, b+112, b+96, b+80)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = el
	goto N
l:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if ca == 0 {
		goto x
	}
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aV
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9166(m, b+1440, b+48, 626656, b+32, 6089424, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = er
	goto c
O:
	if aU == 0 {
		goto c
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	b9 = Fn10003(m, b+64)
	a = m.M
	if b9 == 0 {
		goto c
	}
	goto l
v:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ad)
	goto w
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a7, b, a8, a9, ba, bb, d, bc, p, bd, D, be, S, g, bf, T int32
	var bg, bh, U, h, V, bi, bj, bk, bl, bm, q, bn, E, bo, W, i int32
	var bp, X, bq, br, Y, j, Z, bs, bt, bu, bv, f, aa, ab, ac, bw int32
	var bx, ad, r, by, s, F, bz, ae, af, ag, bA, bB, bC, bD, bE, ah int32
	var l, ai, bF, bG, bH, bI, aj, ak, G, e, al, bJ, bK, bL, bM, bN int32
	var bO, bP, am, n, an, bQ, bR, bS, bT, H, bU, bV, bW, bX, I int32
	var c, bY, bZ, b0, b1, ao, b2, b3, b4, b5, b6, t, b7, u, ap, b8 int64
	var b9, ca, cb, cc, aq, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var ar, as, at, co, au, av, cp, cq, o, cr, cs, v, ct, cu, aw, cv int64
	var cw, cx, cy, cz, cA, cB, ax, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, w, J, ay, az, aA, x, aB, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, aC, cV, cW, cX, cY, cZ, aD, aE, c0, c1, c2, c3, aF, aG, c4 int64
	var c5, aH, aI, c6, c7, c8, c9, aJ, da, db, dc, dd, de, df, dg, dh int64
	var y, di, dj, dk, dl, aK, dm, dn, do, aL, aM, dp, dq, aN, z, dr int64
	var ds, dt, du, aO, aP, aQ, aR, K, L, dv, dw, dx, dy, aS, aT, aU int64
	var A, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aV, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, aW, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, aX, aY, d8, aZ, N, a0, d9, ea, eb, ec int64
	var ed, O, ee, B, ef, a1, eg, k, eh, P, ei, C, ej, a2, ek, a3 float64
	var Q, el, em, en, eo, ep, eq, er, es, et, R, a4, a5, eu, ev, ew float64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, a6 float64
	a7 = m.G0
	b = a7 - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(a8-(b+1584)) < 131073 {
		goto d
	}
	Fn8678(m, b+1584)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
d:
	c = 0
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
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bZ
	Fn10157(m, b+1568, b+1040, 368, 5857800)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b1
	bb = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = Fn10129(m, b+1024, 605200, 3)
	a = m.M
	if bc == bb {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(l1)
	p = d + l1
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1120)))
	ed = *(*float64)(unsafe.Add(a, uint32(p)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ao
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b2
	Fn10157(m, b+1520, b+1008, 605456, 5857872)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b4
	D = Fn10106(m, 0, 2)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b6
	Fn10157(m, b+1488, b+992, 128032, 5857944)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if t == 0 {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if t != 7 {
		u = t
		B = O
		goto e
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		u = t
		B = O
		goto e
	}
l:
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[24]))))
	ee = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	u = b7
	B = ee
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = B
	S = 3
	Fn9120(m, b+1456, S)
	a = m.M
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	g = d + base.I32_trunc_sat_f64_u(ef)
	bf = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4695475882570022912
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = B
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if T != 0 {
		goto m
	}
	bg = Fn10115(m, 841576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(bg)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ap
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ca
	Fn9394(m, b+1312, b+976, 2537952, b+960)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cc
	Fn10112(m, D, 0, b+944)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+D))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 72
	a1 = base.F64_convert_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = a1
	U = 4
	Fn9120(m, b+1424, U)
	a = m.M
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	h = d + base.I32_trunc_sat_f64_u(eg)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1220789187
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4695474714338918400
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693368118779576320
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4695475057936302080
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = a1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if V != 0 {
		goto o
	}
	bi = Fn10115(m, 841616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bi)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aq
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	Fn9394(m, b+1312, b+928, 2538024, b+912)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
p:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cl
	Fn9870(m, b+1312, b+896, b+880, b+864)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
k:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cn
	Fn10157(m, b+1312, b+848, 368, 5858016)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	k = base.F64_convert_i32_u(l1)
	bm = Fn10129(m, b+832, 111704, 4)
	a = m.M
	if bm == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = k
	q = d + l1
	at = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1120)))
	eh = *(*float64)(unsafe.Add(a, uint32(q)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	co = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = co
	Fn10157(m, b+1312, b+816, 605456, 5858088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = au
	E = Fn10106(m, 0, 2)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cq
	Fn10157(m, b+1312, b+800, 128032, 5858160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = o
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cr
	if o == 0 {
		goto r
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if o != 7 {
		v = o
		C = P
		goto f
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		v = o
		C = P
		goto f
	}
r:
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[24]))))
	ei = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	v = cs
	C = ei
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = C
	W = 3
	Fn9120(m, b+1312, W)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cu
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	i = d + base.I32_trunc_sat_f64_u(ej)
	bp = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bp)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695478012873801728
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = C
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if X != 0 {
		goto s
	}
	bq = Fn10115(m, 841800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(bq)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	Fn9394(m, b+1312, b+784, 2538096, b+768)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
t:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cz
	Fn10112(m, E, 0, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+E))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 72
	a2 = base.F64_convert_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = a2
	Y = 4
	Fn9120(m, b+1312, Y)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cB
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	j = d + base.I32_trunc_sat_f64_u(ek)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1220789187
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695477050801127424
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693364545366786048
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4695477394398511104
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = a2
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if Z != 0 {
		goto u
	}
	bs = Fn10115(m, 841840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(bs)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	Fn9394(m, b+1312, b+736, 2538168, b+720)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
v:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	Fn9870(m, b+1312, b+704, b+688, b+672)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cM
	Fn10157(m, b+1312, b+656, 368, 5858232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = w
	J = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = w
	f = d + l1
	aa = b + 1104
	ab = b + 1072
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ac = base.I32_wrap_i64(ay)
	Q = float64(0)
w:
	az = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = k
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aA
	el = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = el
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = k
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = x
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aB
	em = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aA
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cO
	Fn9876(m, b+1504, b+640, b+624, b+608, b+592)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cU
	Fn9900(m, b+1376, b+576, b+560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aC
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cV
	if base.I32_wrap_i64(aC) != 0 {
		goto g
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(en) != 0 {
		goto g
	}
	ad = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == 7 {
		goto x
	}
	r = ad
y:
	if r == 0 {
		s = ad
		goto z
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = by
z:
	if s == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[57])))
	if int32(uint32(F)>>16) != s {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ae = d + bz
	af = F & 65535
	ag = af << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cX
	ep = *(*float64)(unsafe.Add(a, uint32(ae+ag+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ep
A:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	Fn2988(m, b+1536, l1, b+416)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c1
	Fn5526(m, b+1312, l1, b+400)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c3
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	Fn3492(m, b+1312, l1, b+384)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c5
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	Fn3492(m, b+1312, l1, b+368)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c7
	ah = 2
	Fn9120(m, b+1472, ah)
	a = m.M
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	l = d + base.I32_trunc_sat_f64_u(eq)
	er = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = er
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(c8)
	es = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = es
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(c9)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if ai != 0 {
		goto B
	}
	bF = Fn10115(m, 841888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bF)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	da = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dc
	Fn9394(m, b+1312, b+352, 2538240, b+336)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
C:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	et = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	Fn2986(m, b+1312, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dh
	Fn10157(m, b+1440, b+320, 128032, 5858376)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if y == 0 {
		goto i
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if y != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto i
	}
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = y
	a5 = R
	ak = base.I32_wrap_i64(y)
E:
	G = 7
	Fn9120(m, b+1344, G)
	a = m.M
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	e = d + base.I32_trunc_sat_f64_u(eu)
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ev
	di = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(di)
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ew
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(dj)
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ex
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = et
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(dk)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(dd)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(G)
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = ey
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = a5
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(G)
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if al != 0 {
		goto F
	}
	bJ = Fn10115(m, 841920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(bJ)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	Fn9394(m, b+1312, b+304, 2538312, b+288)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
G:
	aL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = k
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aL
	ez = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = k
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dq
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))))
	eA = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aN
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aM
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	du = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = du
	Fn9876(m, b+1312, b+272, b+256, b+240, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	Fn10157(m, b+1312, b+208, 641632, 5858448)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	Fn10157(m, b+1312, b+192, 674048, 5858520)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dy
	Fn9870(m, b+1312, b+176, b+160, b+144)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = k
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aT
	eB = *(*float64)(unsafe.Add(a, uint32(f)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = eB
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = k
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aU
	eC = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = eC
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dC
	Fn9876(m, b+1312, b+128, b+112, b+96, b+80)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dG
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	am = 2
	Fn9120(m, b+1312, am)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dJ
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	n = d + base.I32_trunc_sat_f64_u(eE)
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = eF
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(dH)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = eD
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if an != 0 {
		goto H
	}
	bQ = Fn10115(m, 841992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bQ)
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	Fn9394(m, b+1312, b+64, 2538384, b+48)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
I:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dT
	Fn9901(m, b+1312, b+32, b+16, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	I = b + 1360
J:
	eb = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ec
	m.G0 = b + 3632
	return
a:
	return
m:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(T)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(V)
	goto p
s:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(X)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(Z)
	goto v
K:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ea
	Fn10157(m, b+1536, b+464, 183536, 5858664)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	I = b + 1536
	goto J
g:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dV
	Fn10157(m, b+1552, b+544, 214592, 5858592)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if aW != 1 {
		goto L
	}
	if ay != 1 {
		goto b
	}
	if base.F64_eq(a6, a3) != 0 {
		goto c
	}
b:
	if w&4294967167 != 67 {
		goto M
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d5
j:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aY
	*(*int64)(unsafe.Add(a, uint32(ab))) = aY
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = Q
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(aa))) = d8
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aZ
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = N
	Fn10143(m, b+1392, 5, b+1056)
	a = m.M
	Q = base.F64_add(Q, float64(1))
	goto w
x:
	r = base.I32_trunc_sat_f64_u(eo)
	goto y
h:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	Fn9162(m, b+1312, b+432, 621792, 5858304)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ai)
	goto C
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	a4 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = base.I64_extend_i32_u(aj) & 255
	a5 = a4
	ak = aj
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(al)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(an)
	goto I
c:
	goto K
L:
	H = base.I32_wrap_i64(aW)
	if H&-129 != 67 {
		goto N
	}
	if ac&-129 == 67 {
		goto O
	}
N:
	if H != ac {
		goto b
	}
	if H != 4 {
		goto P
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dZ
	bU = Fn10146(m, b+528, b+512)
	a = m.M
	if bU == 0 {
		goto c
	}
	goto b
P:
	if base.I32_trunc_sat_f64_u(a6) == base.I32_trunc_sat_f64_u(a3) {
		goto c
	}
	goto b
O:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d3
	bV = Fn10130(m, b+496, b+480)
	a = m.M
	if bV == 0 {
		goto b
	}
	goto c
M:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	Fn9072(m, b+1312, b+448)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, aW, aX, d, h, aY, aZ, a0, a1, z, A, a2, I, i, a3 int32
	var a4, J, a5, a6, K, l, a7, a8, L, a9, ba, bb, s, t, bc, f int32
	var N, bd, be, bf, bg, bh, bi, bj, bk, O, B, P, e, Q, bl, bm int32
	var R, bn, C, bo, bp, bq, S, br, bs, bt, j, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, T, D, U int32
	var V, E, u, bM, bN, bO, bP, q, W, bQ, v, bR, bS, bT, bU, X int32
	var n, bV, bW, Y, bX, bY, Z, g, bZ, b0, aa, b1, b2, b3, b4, b5 int32
	var b6, ab, k, ac, ad, b7, b8, b9, ca, cb int32
	var c, ae, cc, cd, ce, cf, cg, af, ag, ch, ci, cj, ck, cl, ah, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ai, cx, cy, cz, cA, cB int64
	var aj, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, ak, al, cM, cN, am int64
	var an, cO, cP, cQ, cR, o, cS, cT, cU, cV, p, ao, ap, cW, cX, cY int64
	var cZ, c0, aq, ar, c1, as, c2, c3, c4, w, x, at, au, av, c5, c6 int64
	var c7, c8, aw, ax, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, ay, az, aA, aB, r, aC, dt, du int64
	var dv, dw, dx, dy, aD, aE, aF, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, aG, aH, aI, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, aJ, dZ, d0, d1, d2, d3, aK, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, y, F, aL, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, aM, aN, aO, eA, eB, eC, eD, eE, aP, aQ, eF, eG, aR, aS float64
	var eH, eI, eJ, aT, aU, eK, eL, eM, eN, eO, G, H, eP float64
	aV = m.G0
	b = aV - 3840
	m.G0 = b
	if 33030144 <= uint32(b+1712) {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aW-(b+1712)) < 131073 {
		goto i
	}
	Fn8678(m, b+1712)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	h = d + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1120)))
	ey = *(*float64)(unsafe.Add(a, uint32(h)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ae
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cc
	Fn10157(m, b+1680, b+1128, 487464, 5406288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ce
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	ez = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ez))))
	aM = base.F64_convert_i32_u(a0)
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = aM
	aO = aM
p:
	z = base.F64_eq(aO, float64(0))
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(z ^ 1)
	A = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	eA = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))))
	I = 3
	Fn9120(m, b+1600, I)
	a = m.M
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	i = d + base.I32_trunc_sat_f64_u(eB)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(a2)
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a3)
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = eA
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if J != 0 {
		goto q
	}
	a5 = Fn10115(m, 706536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(a5)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ag
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cj
	Fn9394(m, b+3824, b+1096, 2466384, b+1080)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
r:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cl
	Fn10112(m, A, 0, b+1064)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+A))) = 1
	K = 3
	Fn9120(m, b+1584, K)
	a = m.M
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	l = d + base.I32_trunc_sat_f64_u(eC)
	a7 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(a7)
	a8 = 18439
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(a8)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694315829083242496
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = base.F64_convert_i32_u(A)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if L != 0 {
		goto s
	}
	a9 = Fn10115(m, 706576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(a9)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ah
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = co
	Fn9394(m, b+3824, b+1048, 2466456, b+1032)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
t:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cw
	Fn9876(m, b+3824, b+1016, b+1000, b+984, b+968)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1120)))
	eD = *(*float64)(unsafe.Add(a, uint32(h)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ai
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cx
	s = b + 1280
	t = b + 952
	bc = m.G0
	f = bc - 48
	m.G0 = f
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if N == 6 {
		goto u
	}
	if N != 33 {
		goto v
	}
	cy = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cz
	Fn8721(m, f+32, f+16)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cB
	Fn8779(m, s, f)
	a = m.M
k:
	m.G0 = f + 48
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aj+-1) {
		goto w
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto l
	}
m:
	Fn10017(m, 42, 243456)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	if base.I32_wrap_i64(af) != 1 {
		z = 0
		goto j
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aN) == 0)
	goto j
o:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cg
	Fn9872(m, b+1648, b+1112)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if af != 1 {
		goto x
	}
	aO = aN
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(J)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(L)
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = *(*float64)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+base.I32_trunc_sat_f64_u(eE))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[65]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(bf)>>4) & 1)
	goto k
v:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto k
l:
	Fn9120(m, b+3824, 4)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cH
	Fn10157(m, b+1664, b+920, 376, 5406360)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cL
	Fn9306(m, b+3824, b+904, b+888)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = -2251799813685248
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = al
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = al
	Fn9895(m, l0, b+872, b+856, b+840, 0, b+1272)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = am
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if an == 72 {
		goto y
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cP
	Fn9115(m, b+1696, b+824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cR
	Fn10116(m, b+808)
	a = m.M
y:
	O = base.I32_trunc_sat_f64_u(eF)
	B = d + O
	P = b + 1208
	e = 0
b:
	if an != 72 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if Q <= e {
		goto c
	}
	if uint32(Q) <= uint32(e) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bl) <= uint32(e) {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+bm+e<<3)))
	if o == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(o) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = o
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ar
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c1
	if base.I32_wrap_i64(ar) != 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = base.F64_convert_i32_u(O)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = as
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c2
	Fn9424(m, b+3824, b+744, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c4
B:
	j = e + 1
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	Fn10157(m, b+3824, b+728, 704528, 5406432)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = at
	Fn10157(m, b+1632, b+712, 128016, 5406504)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if av == 0 {
		e = j
		goto b
	}
	if av != 7 {
		goto C
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(eI) == 0 {
		e = j
		goto b
	}
C:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c6
	Fn10157(m, b+1616, b+696, 704528, 5406576)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c8
	Fn10157(m, b+3824, b+680, 128040, 5406648)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if aw == 0 {
		e = j
		goto b
	}
	if aw != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(eJ) == 0 {
		e = j
		goto b
	}
D:
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1576)))
	if ax != 9 {
		goto E
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = da
	Fn8799(m, b+3824, b+648)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dc
F:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = di
	bA = Fn10129(m, b+632, 704512, 6)
	a = m.M
	if bA == 0 {
		goto G
	}
	aT = float64(706616)
	aU = float64(706728)
H:
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dy
	Fn10157(m, b+3824, b+600, 593312, 5406864)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1104)))
	eK = *(*float64)(unsafe.Add(a, uint32(h)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dz
	Fn10157(m, b+3824, b+584, 465008, 5406936)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dA
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = eL
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dC
	Fn10157(m, b+1552, b+568, 704528, 5407008)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dE
	Fn10157(m, b+1536, b+552, 3152, 5407080)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dG
	Fn9918(m, b+1520, b+536)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if dH&4294967167 != 67 {
		goto I
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dJ
J:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aH
	*(*int64)(unsafe.Add(a, uint32(P))) = aH
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aG
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 4694320364568707072
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 4681425292198150144
	Fn10143(m, b+3824, 3, b+1192)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	T = 2
	D = Fn10106(m, 0, T)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[66]))))
	E = U * 12
	u = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	if uint32(bM) <= uint32(u) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67]))) = u + V
	bN = *(*int32)(unsafe.Add(a, _consts[69]))
	bO = 72
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(u)>>4)))) = uint8(bO)
	q = u
L:
	W = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bQ + q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dO
	Fn10157(m, b+1488, b+504, 704528, 5407152)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dQ
	Fn10157(m, b+1472, b+488, 128016, 5407224)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dS
	Fn10112(m, q, 0, b+472)
	a = m.M
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dU
	Fn10157(m, b+1456, b+456, 704528, 5407296)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dW
	Fn10157(m, b+1440, b+440, 128040, 5407368)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dY
	Fn10112(m, q, 1, b+424)
	a = m.M
	X = 3
	Fn9120(m, b+1424, X)
	a = m.M
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	n = d + base.I32_trunc_sat_f64_u(eN)
	bV = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bV)
	bW = 328
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(bW)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aU
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 4611686018427387904
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if Y != 0 {
		goto M
	}
	bX = Fn10115(m, 707192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = base.F64_convert_i32_u(bX)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d1
	Fn9394(m, b+3824, b+408, 2466528, b+392)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
N:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d3
	Fn10112(m, D, 0, b+376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+D))) = 1
	Z = 4
	Fn9120(m, b+1408, Z)
	a = m.M
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	g = d + base.I32_trunc_sat_f64_u(eO)
	bZ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dM)
	b0 = 18627
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(b0)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = eM
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694321807677718528
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(D)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if aa != 0 {
		goto O
	}
	b1 = Fn10115(m, 707232)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = base.F64_convert_i32_u(b1)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aK
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	Fn9394(m, b+3824, b+360, 2466600, b+344)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
P:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	Fn9870(m, b+1392, b+328, b+312, b+296)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ee
	Fn10157(m, b+1376, b+280, 593496, 5407440)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eg
	Fn10157(m, b+1360, b+264, 704528, 5407512)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ei
	Fn10157(m, b+3824, b+248, 128032, 5407584)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if y == 0 {
		goto Q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if y != 7 {
		F = y
		H = G
		goto n
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		F = y
		H = G
		goto n
	}
Q:
	F = 7
	H = float64(0)
n:
	ab = 3
	Fn9120(m, b+1344, ab)
	a = m.M
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	k = d + base.I32_trunc_sat_f64_u(eP)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(F)
	ac = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 4694322701030916096
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ab)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if ad != 0 {
		goto R
	}
	b7 = Fn10115(m, 707312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1144)) = base.F64_convert_i32_u(b7)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = el
	Fn9394(m, b+3824, b+232, 2466672, b+216)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
S:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = er
	Fn9870(m, b+1328, b+200, b+184, b+168)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	Fn9870(m, b+3824, b+152, b+136, b+120)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	e = j
	goto b
w:
	if aj == 0 {
		goto m
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cD
	bg = Fn10003(m, b+936)
	a = m.M
	if bg == 0 {
		goto m
	}
	goto l
d:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = aq
	goto e
c:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if cY != 0 {
		goto T
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto U
	}
T:
	Fn10117(m)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	Fn9116(m, b+3824, b+760)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
U:
	m.G0 = b + 3840
	return
z:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cT
	Fn9207(m, b+3824, b+792)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cV
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	C = d + base.I32_trunc_sat_f64_u(eG)
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bo) < 3 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bp) <= 2 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+bq)+16))
	if p == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
h:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	if 1 < uint64(ap+-1) {
		goto W
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1240))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		j = e
		goto f
	}
	goto c
A:
	if o&4398046511104 != 0 {
		R = b + 3824
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
g:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ao
	goto h
V:
	if p&4398046511104 != 0 {
		S = b + 1240
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1240)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
W:
	if ap == 0 {
		j = e
		goto f
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cX
	br = Fn10003(m, b+776)
	a = m.M
	if br == 0 {
		j = e
		goto f
	}
	goto c
E:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = de
	Fn10157(m, b+3824, b+664, 46288, 5406720)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dg
	goto F
G:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dk
	bB = Fn10129(m, b+616, 155960, 4)
	a = m.M
	if bB != 0 {
		aT = float64(706792)
		aU = float64(706912)
		goto H
	}
	if ax != 9 {
		goto X
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	Fn8799(m, b+3824, b+88)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = do
Y:
	ay = 4694320089690800128
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = az
	aA = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn9118(m, b+3824, b+72, b+56, b+40, b+24)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = du
	Fn10015(m, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	Fn10157(m, b+3824, b+104, 46288, 5406792)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ds
	goto Y
I:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	Fn9072(m, b+3824, b+520)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto J
K:
	bP = Fn10019(m, V, 72)
	a = m.M
	q = bP
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(Y)
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aa)
	goto P
R:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ad)
	goto S
}
func Fn6252(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a2, a, a3, a4, a5, D, d, E, w, a6, F, x, y, e, G, a7 int32
	var a8, H, a9, z, ba, bb, bc, I, bd, be, J, bf, bg, bh, bi, K int32
	var L, bj, k, N, O, j, l, bk, bl, f, bm, bn, bo, bp, bq, br int32
	var bs, n, bt, P, bu, bv, bw, o, bx, Q, by, bz, p, q, R, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, r, bL, S, bM, bN, bO int32
	var bP, bQ, s, t, T, bR, bS, bT, bU, bV, bW, bX, bY int32
	var c, U, V, W, X, Y, Z, bZ, b0, b1, b2, g, b3, b4, b5, b6 int64
	var h, aa, ab, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ac, ci int64
	var cj, ck, cl, cm, cn, co, A, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, ad, ae, cA, af, cB, u, v, ag, cC, cD, cE, cF, cG, cH int64
	var cI, ah, cJ, cK, ai, aj, ak, al, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var am, an, ao, ap, cT, cU, cV, aq, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, ar, dc, dd, de, df, dg, as, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, B, ds, dt, du, at, i int64
	var au, av, dv, dw, aw, dx, dy, ax, ay, az, aA, aB, aC, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aD int64
	var aE, dR, dS, aF, dT, dU, dV, dW, dX, aG, dY, dZ, d0, d1, d2, aH int64
	var aI, aJ, aK, aL, aM, d3, d4, d5, d6, d7, d8, d9, ea, aN, eb, ec int64
	var ed, ee, ef, eg, eh, C, ei, ej, ek, el, em, aO, aP, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew int64
	var ex, ey, aQ, aR, ez, eA, aS, aT, eB, eC, eD, eE, aU, aV, aW, aX float64
	var aY, aZ, eF, eG, a0, a1 float64
	a2 = m.G0
	a = a2 - 3872
	m.G0 = a
	if 33030144 <= uint32(a+1824) {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(a3-(a+1824)) < 131073 {
		goto l
	}
	Fn8678(m, a+1824)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = U
	V = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = V
	W = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	Fn9121(m, a+1808, a+1264, a+1248, a+1232)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	D = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	E = Fn10106(m, D, 2)
	b = m.M
	w = d + E
	*(*int32)(unsafe.Add(b, uint32(w))) = D
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(E)
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = X
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Y
	ex = *(*float64)(unsafe.Add(b, uint32(l1)))
	Z = int64(*(*uint32)(unsafe.Add(b, uint32(l1)+8)))
	if Z == Y {
		goto s
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = b0
	Fn9115(m, a+1776, a+1216)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = b2
	Fn10116(m, a+1200)
	b = m.M
s:
	F = base.I32_trunc_sat_f64_u(ex)
	x = d + F
	y = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	e = 0
b:
	if Z != 72 {
		goto t
	}
	G = *(*int32)(unsafe.Add(b, uint32(x)))
	if G <= e {
		goto c
	}
	if uint32(G) <= uint32(e) {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(a7) <= uint32(e) {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+a8+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = g
e:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ae
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cA
	if base.I32_wrap_i64(ae) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(F)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = af
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cB
	Fn9424(m, a+1744, a+960, e)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
v:
	f = e + 1
f:
	u = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = v
	Fn10157(m, a+1552, a+944, 3152, 4404696)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ag
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cC
	if base.I32_wrap_i64(ag) != 6 {
		goto w
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cE
	Fn10157(m, a+1696, a+736, 3152, 4404768)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cI
	Fn8778(m, a+1504, a+720)
	b = m.M
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if 1 < uint64(ah+-1) {
		goto x
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto m
	}
n:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dp
	Fn8757(m, a+1552, a+608, a+592)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dr
y:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = B
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ds
	if 1 < uint64(B+-1) {
		goto z
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto g
	}
h:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dQ
	Fn10157(m, a+1552, a+336, 368, 4404840)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aE
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aD
	Fn9900(m, a+1632, a+320, a+304)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if 1 < uint64(aF+-1) {
		goto A
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto i
	}
B:
	bW = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if bW == 0 {
		goto o
	}
	er = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eu
	Fn9166(m, a+1552, a+272, 3152, a+256, 4405056, 1)
	b = m.M
	bX = m.ExcPending
	if bX == 0 {
		ev = *(*int64)(unsafe.Add(b, uint32(a)+1560))
		*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ev
		ew = *(*int64)(unsafe.Add(b, uint32(a)+1552))
		*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ew
		e = f
		goto b
	}
a:
	return
o:
	Fn10017(m, 42, 96824)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ad
	goto e
c:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if b9 != 0 {
		goto C
	}
	ez = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.I32_trunc_sat_f64_u(ez) == 0 {
		goto D
	}
C:
	Fn10117(m)
	b = m.M
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cb
	Fn9116(m, a+1552, a+1152)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
D:
	eA = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	J = 0
	bf = *(*int32)(unsafe.Add(b, _consts[6]))
	bg = Fn10113(m, bf+4531, J)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(bg)
	bh = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(eA))+12))
	if bh == J {
		goto E
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cd
	Fn10157(m, a+1552, a+1136, 221528, 4405344)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ch
	K = 0
	L = Fn10106(m, K, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+L))) = K
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(L)
	ac = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ac
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = co
	Fn9876(m, l0, a+1120, a+1104, a+1088, a+1072)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
F:
	m.G0 = a + 3872
	return
t:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = b4
	Fn9207(m, a+1552, a+1184)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = b6
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	z = d + base.I32_trunc_sat_f64_u(ey)
	ba = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(ba) < 3 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(bb) <= 2 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(b, uint32(z)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+bc)+16))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = h
k:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if 1 < uint64(ab+-1) {
		goto H
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		f = e
		goto f
	}
	goto c
u:
	if g&4398046511104 != 0 {
		H = a + 1552
		*(*int64)(unsafe.Add(b, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
j:
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aa
	goto k
G:
	if h&4398046511104 != 0 {
		I = a + 1520
		*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
H:
	if ab == 0 {
		f = e
		goto f
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b8
	bd = Fn10003(m, a+1168)
	b = m.M
	if bd == 0 {
		f = e
		goto f
	}
	goto c
E:
	k = 0
	N = 2
	O = Fn10106(m, k, N)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+O))) = k
	A = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = base.F64_convert_i32_u(O)
	j = Fn10049(m, y, 72)
	b = m.M
	l = d + j
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = j + 16
	*(*int32)(unsafe.Add(b, uint32(l))) = k
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cq
	Fn10109(m, j, k, a+1056)
	b = m.M
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cs
	Fn10109(m, j, 1, a+1040)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(l))) = N
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = A
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cz
	Fn9194(m, l0, a+1024, a+1008, a+992, a+976)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto F
w:
	br = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if br == 0 {
		goto I
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = an
	ao = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ap
	Fn9303(m, a+1552, a+928, a+912, -378767545)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cU
	eB = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	Fn9120(m, a+1616, 2)
	b = m.M
	eC = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	n = d + base.I32_trunc_sat_f64_u(eC)
	*(*uint8)(unsafe.Add(b, uint32(n)+16)) = uint8(cV)
	*(*float64)(unsafe.Add(b, uint32(n)+24)) = eB
	bt = 1
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(bt)
	P = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[73])))
	if P != 0 {
		goto J
	}
	bu = Fn10115(m, 513792)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(bu)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aq
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cY
	Fn9394(m, a+1552, a+896, 2311224, a+880)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
K:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c4
	Fn9870(m, a+1552, a+864, a+848, a+832)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c6
	e = f
	goto b
m:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aj
	ak = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = al
	Fn9303(m, a+1648, a+688, a+672, -1892672149)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cQ
	Fn9870(m, a+1552, a+656, a+640, a+624)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = cS
	goto y
x:
	if ah == 0 {
		goto n
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cK
	bo = Fn10003(m, a+704)
	b = m.M
	if bo == 0 {
		goto n
	}
	goto m
I:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c8
	Fn9120(m, a+1552, 2)
	b = m.M
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = da
	eD = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	o = d + base.I32_trunc_sat_f64_u(eD)
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	*(*float64)(unsafe.Add(b, uint32(o)+24)) = eE
	db = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*uint8)(unsafe.Add(b, uint32(o)+16)) = uint8(db)
	bx = 1
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(bx)
	Q = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[74])))
	if Q != 0 {
		goto L
	}
	by = Fn10115(m, 513816)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(by)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ar
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = de
	Fn9394(m, a+1552, a+816, 2311296, a+800)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
M:
	p = Fn10049(m, y, 72)
	b = m.M
	q = d + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + 16
	R = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = R
	df = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dg
	Fn10109(m, p, R, a+784)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(q))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(p)
	as = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = as
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dj
	Fn9301(m, a+1552, a+768, a+752)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dl
	e = f
	goto b
J:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(P)
	goto K
L:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(Q)
	goto M
g:
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = at
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = i
	au = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = i
	av = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i
	Fn9121(m, a+1680, a+560, a+544, a+528)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dw
	Fn8778(m, a+1424, a+512)
	b = m.M
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if 1 < uint64(aw+-1) {
		goto N
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto p
	}
q:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dM
	Fn8759(m, a+1552, a+384, a+368, a+352)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dO
	goto h
z:
	if B == 0 {
		goto g
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = du
	bC = Fn10003(m, a+576)
	b = m.M
	if bC != 0 {
		goto h
	}
	goto g
p:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ay
	az = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	Fn9303(m, a+1552, a+480, a+464, 1512546099)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aB
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dE
	Fn9876(m, a+1552, a+448, a+432, a+416, a+400)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dG
	goto h
N:
	if aw == 0 {
		goto q
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dy
	bE = Fn10003(m, a+496)
	b = m.M
	if bE == 0 {
		goto q
	}
	goto p
i:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dW
	Fn9120(m, a+1664, 2)
	b = m.M
	eF = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	r = d + base.I32_trunc_sat_f64_u(eF)
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	*(*float64)(unsafe.Add(b, uint32(r)+24)) = eG
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*uint8)(unsafe.Add(b, uint32(r)+16)) = uint8(dX)
	bL = 1
	*(*uint16)(unsafe.Add(b, uint32(r))) = uint16(bL)
	S = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[75])))
	if S != 0 {
		goto O
	}
	bM = Fn10115(m, 513768)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(bM)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aG
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d0
	Fn9394(m, a+1552, a+240, 2311152, a+224)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
P:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = d2
	bO = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if bO == 0 {
		goto Q
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aI
	aJ = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aK
	Fn9303(m, a+1552, a+208, a+192, -378767545)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aL
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d6
	Fn9870(m, a+1552, a+176, a+160, a+144)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d8
R:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eh
	Fn10157(m, a+1552, a+80, 503600, 4404912)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = C
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ei
	if 1 < uint64(C+-1) {
		goto S
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		e = f
		goto b
	}
r:
	el = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = em
	Fn10157(m, a+1552, a+48, 368, 4404984)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aP
	en = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a))) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eq
	Fn9901(m, a+1552, a+32, a+16, a)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = f
	goto b
A:
	if aF == 0 {
		goto i
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dU
	bK = Fn10003(m, a+288)
	b = m.M
	if bK != 0 {
		goto B
	}
	goto i
O:
	*(*uint16)(unsafe.Add(b, uint32(r)+6)) = uint16(S)
	goto P
Q:
	s = Fn10049(m, y, 72)
	b = m.M
	t = d + s
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = s + 16
	T = 0
	*(*int32)(unsafe.Add(b, uint32(t))) = T
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ea
	Fn10109(m, s, T, a+128)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(t))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(s)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aN
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ed
	Fn9301(m, a+1552, a+112, a+96)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ef
	goto R
S:
	if C == 0 {
		goto r
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ek
	bT = Fn10003(m, a+64)
	b = m.M
	if bT != 0 {
		e = f
		goto b
	}
	goto r
	goto o
}
func Fn8775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, J, K, L, N, o, d, p, O, P, q, r, Q, R, h, s int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, t, ad, ae, af, ag int64
	var ah, ai, u, v, aj, ak, w, al, x, am, an, ao, y, ap, aq, ar int64
	var as int64
	var at, b, au, z, av, aw, c, A, i, ax, ay, az, aA, aB, aC, aD int32
	var j, aE, aF, aG, k, B, aH, aI, l, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, C, D, E, F, f, aR, aS, aT, G, H, aU, n, I, g float64
	e = 0
	at = m.G0
	b = at - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	Fn8720(m, b+384, b+272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	z = b + 368
	av = 0
	aw = m.G0
	c = aw - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b+256)))
	i = A + base.I32_trunc_sat_f64_u(aQ)
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax == av {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ay != 0 {
		goto i
	}
h:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = o
b:
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(z))) = P
	m.G0 = c + 16
	q = 4678206471907835904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn9224(m, b+416, b+240, b+224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	h = *(*int64)(unsafe.Add(a, uint32(b)+424))
	s = h & 4294967295
	if s != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto e
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn8774(m, l0, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	m.G0 = b + 432
	return
a:
	return
i:
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int64)(unsafe.Add(a, uint32(A+az)))
	if d == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(c))) = p
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn9998(m, c, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
c:
	Fn10017(m, 42, 70744)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 70680)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 70608)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if s != 6 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn9876(m, b+352, b+208, b+192, b+176, b+160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(t+-1) {
		goto m
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+352))
	E = float64(0)
	j = base.F64_gt(D, E) | base.F64_lt(D, E)
n:
	F = base.F64_convert_i32_s(j)
	if j != 0 {
		g = F
		goto d
	}
	f = F
o:
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn9305(m, b+320, b+128, b+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aF != 0 {
		goto p
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		g = f
		goto d
	}
p:
	u = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn9303(m, b+416, b+96, b+80, 378559351)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = al
	if base.I32_wrap_i64(w) != 2 {
		goto q
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto k
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if k&-129 == 67 {
		goto c
	}
	if k < 6 {
		goto c
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aT) == 0) != 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	B = base.I32_wrap_i64(x)
	if B == 7 {
		goto f
	}
	if B != 33 {
		goto r
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn8776(m, b+416, b+64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto s
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+416))
	H = float64(0)
	l = base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1
g:
	n = base.F64_convert_i32_u(l)
t:
	I = float64(0)
	if base.F64_gt(n, I)|base.F64_lt(n, I) == 1 {
		goto c
	}
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto j
m:
	if base.B2i32(t == 0) != 0 {
		f = float64(0)
		goto o
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	aD = Fn10003(m, b+144)
	a = m.M
	j = aD
	goto n
f:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+base.I32_trunc_sat_f64_u(aU))+4)))
	n = base.F64_convert_i32_u(aM & 1)
	goto t
r:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	Fn9295(m, b+400, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if aK != 7 {
		g = f
		goto d
	}
	goto f
s:
	if base.B2i32(y == 0) != 0 {
		l = 1
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	aI = Fn10003(m, b+48)
	a = m.M
	l = base.B2i32(aI == 0)
	goto g
}
func Fn9377(m *base.Module) int32 {
	b := m.M
	var bM, a, e, bN, bO, bP, c, d, f, g, h, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, i int32
	var j, k, l, n, o, cu, p, q, r, s, cv, cw, t, u, v, w int64
	var cx, cy, x, y, z, A, cz, cA, B, C, D, E, cB, cC, F, G int64
	var H, I, cD, cE, J, K, L, N, cF, cG, O, P, Q, R, cH, cI int64
	var S, T, U, V, cJ, cK, W, X, Y, Z, cL, cM, aa, ab, ac, ad int64
	var cN, cO, ae, af, ag, ah, cP, cQ, ai, aj, ak, al, cR, cS, am, an int64
	var ao, ap, cT, cU, aq, ar, as, at, cV, cW, au, av, aw, ax, cX, cY int64
	var ay, az, aA, aB, cZ, c0, aC, aD, aE, aF, c1, c2, aG, aH, aI, aJ int64
	var c3, c4, aK, aL, aM, aN, c5, c6, aO, aP, aQ, aR, c7, c8, aS, aT int64
	var aU, aV, c9, da, aW, aX, aY, aZ, db, dc, a0, a1, a2, a3, dd, de int64
	var a4, a5, a6, a7, df, dg, a8, a9, ba, bb, dh, di, bc, bd, be, bf int64
	var dj, dk, bg, bh, bi, bj, dl, dm, bk, bl, bm, bn, dn, do, bo, bp int64
	var bq, br, dp, dq, bs, bt, bu, bv, dr, ds, bw, bx, by, bz, dt, du int64
	var bA, bB, bC, bD, dv, dw, bE, bF, dx, dy, dz, dA, bG, bH, bI, bJ int64
	var dB, dC, bK, bL, dD, dE, dF, dG int64
	_ = cq
	bM = m.G0
	a = bM - 2896
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[76]))
	if e != 0 {
		i = e
		goto b
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(b, _consts[0]))
	bP = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	c = Fn10049(m, bP, 7)
	b = m.M
	d = bO + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bN
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474980380672
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[76])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = base.F64_convert_i32_u(c)
	j = 4679393394710020096
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = j
	k = 4681263114233053184
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = o
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = k
	Fn9338(m, a+2832, a+1712, a+1696, a+1680, 10)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	p = 4679393944465833984
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = q
	r = 4681278507395842048
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = s
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cw
	Fn9338(m, a+2832, a+1664, a+1648, a+1632, 10)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	t = 4679298286954217472
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = u
	v = 4681268611791192064
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = w
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cy
	Fn9338(m, a+2832, a+1616, a+1600, a+1584, 10)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	x = 4679303234756542464
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = y
	z = 4681271910326075392
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = A
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cA
	Fn9338(m, a+2832, a+1568, a+1552, a+1536, 10)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	B = 4679346665465839616
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = C
	D = 4681262564477239296
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = E
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cC
	Fn9338(m, a+2832, a+1520, a+1504, a+1488, 10)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	F = 4679395043977461760
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = G
	H = 4681263663988867072
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = I
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cE
	Fn9338(m, a+2832, a+1472, a+1456, a+1440, 10)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	J = 4679396143489089536
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = K
	L = 4681276308372586496
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = L
	N = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = N
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cG
	Fn9338(m, a+2832, a+1424, a+1408, a+1392, 10)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	O = 4679397243000717312
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = P
	Q = 4681275208860958720
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = R
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cI
	Fn9338(m, a+2832, a+1376, a+1360, a+1344, 10)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	S = 4679398342512345088
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = T
	U = 4698060731327709184
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = V
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cK
	Fn9338(m, a+2832, a+1328, a+1312, a+1296, 10)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	W = 4679399991779786752
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = X
	Y = 4698060662608232448
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = Y
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = Z
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cM
	Fn9338(m, a+2832, a+1280, a+1264, a+1248, 10)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aa = 4679401641047228416
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ab
	ac = 4681264763500494848
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ac
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ad
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cO
	Fn9338(m, a+2832, a+1232, a+1216, a+1200, 10)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ae = 4679402740558856192
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = af
	ag = 4681273559593517056
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ah
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cQ
	Fn9338(m, a+2832, a+1184, a+1168, a+1152, 10)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ai = 4679403840070483968
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aj
	ak = 4681265863012122624
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ak
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = al
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cS
	Fn9338(m, a+2832, a+1136, a+1120, a+1104, 10)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	am = 4679352712779792384
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = an
	ao = 4681266962523750400
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ao
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ap
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cU
	Fn9338(m, a+2832, a+1088, a+1072, a+1056, 10)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aq = 4679353812291420160
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ar
	as = 4681267512279564288
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = at
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cW
	Fn9338(m, a+2832, a+1040, a+1024, a+1008, 10)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = 4679354911803047936
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = av
	aw = 4681266412767936512
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aw
	ax = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ax
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cY
	Fn9338(m, a+2832, a+992, a+976, a+960, 10)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ay = 4679404939582111744
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = az
	aA = 4681270261058633728
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aA
	aB = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aB
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c0
	Fn9338(m, a+2832, a+944, a+928, a+912, 10)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aC = 4679406039093739520
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aD
	aE = 4681269711302819840
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aF
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c2
	Fn9338(m, a+2832, a+896, a+880, a+864, 10)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aG = 4679407138605367296
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aH
	aI = 4681274659105144832
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aJ
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c4
	Fn9338(m, a+2832, a+848, a+832, a+816, 10)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aK = 4679408238116995072
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aL
	aM = 4681274109349330944
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aM
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aN
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c6
	Fn9338(m, a+2832, a+800, a+784, a+768, 10)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aO = 4679350513756536832
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aO
	aP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aP
	aQ = 4681272460081889280
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aQ
	aR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aR
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c8
	Fn9338(m, a+2832, a+752, a+736, a+720, 10)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aS = 4679409337628622848
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aS
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aT
	aU = 4681279057151655936
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aU
	aV = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aV
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = da
	Fn9338(m, a+2832, a+704, a+688, a+672, 10)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aW = 4679410437140250624
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aW
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aX
	aY = 4681277957640028160
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aZ
	db = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dc
	Fn9338(m, a+2832, a+656, a+640, a+624, 10)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a0 = 4679411536651878400
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a1
	a2 = 4681277407884214272
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = a2
	a3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a3
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = de
	Fn9338(m, a+2832, a+608, a+592, a+576, 10)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a4 = 4679356561070489600
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a5
	a6 = 4681265313256308736
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = a6
	a7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a7
	df = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dg
	Fn9338(m, a+2832, a+560, a+544, a+528, 10)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a8 = 4679412086407692288
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a9
	ba = 4681270810814447616
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ba
	bb = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bb
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = di
	Fn9338(m, a+2832, a+512, a+496, a+480, 10)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bc = 4679302135244914688
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bd
	be = 4681271360570261504
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = be
	bf = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bf
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dk
	Fn9338(m, a+2832, a+464, a+448, a+432, 10)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bg = 4679305433779798016
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bg
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bh
	bi = 4681273009837703168
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bi
	bj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bj
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dm
	Fn9338(m, a+2832, a+416, a+400, a+384, 10)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bk = 4679413185919320064
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bk
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bl
	bm = 4681269161547005952
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bm
	bn = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bn
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = do
	Fn9338(m, a+2832, a+368, a+352, a+336, 10)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bo = 4679414285430947840
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bp
	bq = 4698060593888755712
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bq
	br = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = br
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dq
	Fn9338(m, a+2832, a+320, a+304, a+288, 10)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bs = 4679415934698389504
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = bs
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bt
	bu = 4681276858128400384
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bu
	bv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bv
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ds
	Fn9338(m, a+2832, a+272, a+256, a+240, 10)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bw = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bx
	by = 4681275758616772608
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = by
	bz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bz
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = du
	Fn9338(m, a+2832, a+224, a+208, a+192, 10)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bA = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bB
	bC = 4681279606907469824
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bC
	bD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bD
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dw
	Fn9338(m, a+2832, a+176, a+160, a+144, 10)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bE = 4681262014721425408
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bE
	bF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bF
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dy
	dz = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dz
	dA = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dA
	Fn9338(m, a+2832, a+128, a+112, a+96, 10)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bG = 4679417034210017280
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bG
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bH
	bI = 4681264213744680960
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bI
	bJ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bJ
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dC
	Fn9338(m, a+2832, a+80, a+64, a+48, 10)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = 4635329916471083008
	cp = *(*int32)(unsafe.Add(b, _consts[80]))
	if cp != 0 {
		goto e
	}
	cq = Fn9376(m)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
e:
	bK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bK
	bL = 4680775480826134528
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bL
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dG
	*(*int64)(unsafe.Add(b, uint32(a))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bK
	Fn9338(m, a+2832, a+32, a+16, a, 10)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(b, _consts[76]))
	i = ct
b:
	m.G0 = a + 2896
	return i
c:
	h = f
	goto d
a:
	return 0
}
